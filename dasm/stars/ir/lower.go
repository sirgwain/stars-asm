package ir

import (
	"fmt"
	"strconv"

	"github.com/sirgwain/stars-asm/dasm/stars/machine"
	"github.com/sirgwain/stars-asm/dasm/stars/sem"
	"github.com/sirgwain/stars-asm/dasm/stars/symresolve"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

type lowerer struct {
	fn       *typeinfo.Function
	cfg      *machine.CFG
	temps    []Local
	tempSeen map[string]bool
	scratch  map[string]int
	names    string
	nextTemp int
}

// Lower converts post-processed semantic IR into low-level C-like IR.
// Unsupported semantic constructs are preserved as comment statements rather
// than guessed at, so the dump remains conservative.
func Lower(src sem.Func, fn *typeinfo.Function) Func {
	l := &lowerer{
		fn:       fn,
		cfg:      src.CFG,
		tempSeen: make(map[string]bool),
		scratch:  make(map[string]int),
	}
	out := Func{Name: fn.Name, Decl: fn.CDecl()}
	l.names = out.Decl
	for _, b := range src.Blocks {
		for _, e := range b.Effects {
			l.names += " " + sem.FormatEffect(e)
		}
	}

	for _, v := range fn.Vars {
		out.Locals = append(out.Locals, Local{Name: v.Name, Type: v.Type})
		l.names += " " + v.Name
	}

	for _, v := range src.RecoveredLocals {
		out.Locals = append(out.Locals, Local{Name: v.Name, Type: v.Type})
		l.names += " " + v.Name
	}

	for _, b := range src.Blocks {
		block := Block{ID: b.ID, Label: b.ID.String(), StartOff: uint32(b.ID)}
		if src.CFG != nil {
			if cfgBlock := src.CFG.Block(b.ID); cfgBlock != nil {
				block.Label = cfgBlock.Label
				block.EndOff = cfgBlock.EndOff
			}
		}
		for _, effect := range b.Effects {
			block.Stmts = append(block.Stmts, l.lowerEffect(effect)...)
		}
		out.Blocks = append(out.Blocks, block)
	}
	out.Locals = mergeLocals(append(out.Locals, l.temps...))
	return out
}

// mergeLocals returns one declaration per local name, in first-declared order.
// The original's block-scoped locals become function-level ones, so locals
// that share a name share a declaration. It has the first local's type, with
// arrays grown to hold every block's array.
func mergeLocals(locals []Local) []Local {
	out := make([]Local, 0, len(locals))
	index := make(map[string]int, len(locals))
	for _, local := range locals {
		if local.Name == "" {
			continue
		}
		i, ok := index[local.Name]
		if !ok {
			index[local.Name] = len(out)
			out = append(out, local)
			continue
		}
		out[i].Type = mergeArrayTypes(out[i].Type, local.Type)
	}
	return out
}

// mergeArrayTypes returns a, or for two arrays, an array of a's element type
// with the larger count in each dimension.
func mergeArrayTypes(a, b typeinfo.Type) typeinfo.Type {
	aa, ok := a.(*typeinfo.Array)
	if !ok {
		return a
	}
	ba, ok := b.(*typeinfo.Array)
	if !ok || typeinfo.Equals(aa, ba) {
		return a
	}
	return &typeinfo.Array{Elem: mergeArrayTypes(aa.Elem, ba.Elem), Count: max(aa.Count, ba.Count)}
}

// lowerEffect lowers an effect into an ordered sequence of statements.
func (l *lowerer) lowerEffect(effect sem.Effect) []Stmt {
	switch e := effect.(type) {
	case *sem.Assign:
		return l.lowerAssign(e)
	case *sem.CallEffect:
		call, ok := l.lowerExpr(e.Call)
		if ok {
			if e.Result == nil {
				return []Stmt{&ExprStmt{Expr: call}}
			}
			if _, unused := e.Result.(*sem.CallResult); unused {
				return []Stmt{&ExprStmt{Expr: call}}
			}
			if dst, ok := e.Result.(sem.LValue); ok {
				return l.lowerAssign(&sem.Assign{Dst: dst, Src: e.Call})
			}
		}
	case *sem.Branch:
		cond, ok := l.lowerExpr(e.Cond)
		if ok {
			return []Stmt{&IfGoto{Cond: cond, TrueLabel: l.blockLabel(e.TrueBlock), FalseLabel: l.blockLabel(e.FalseBlock)}}
		}
	case *sem.TableJump:
		index, ok := l.lowerExpr(e.Index)
		if ok {
			labels := make([]string, len(e.Targets))
			for i, target := range e.Targets {
				labels[i] = l.blockLabel(target)
			}
			enumType, char := e.SwitchedValue()
			var enums []*typeinfo.Enum
			if e.CaseEnum != nil {
				enums = append(enums, e.CaseEnum)
			}
			if enumType != nil {
				enums = append(enums, enumType)
			}
			return []Stmt{&TableJump{Index: index, Labels: labels, Enums: enums, Char: char || e.CharCases}}
		}
	case *sem.Jump:
		return []Stmt{&Goto{Label: l.blockLabel(e.To)}}
	case *sem.Return:
		if e.Value == nil {
			return []Stmt{&Return{}}
		}
		value, ok := l.lowerExpr(e.Value)
		if ok {
			return []Stmt{&Return{Value: value}}
		}
	case *sem.RawEffect:
		return []Stmt{untranslatedEffect(effect)}
	}
	return []Stmt{untranslatedEffect(effect)}
}

// untranslatedEffect preserves an unsupported semantic effect together with
// structured diagnostics for every expression that blocked lowering.
func untranslatedEffect(effect sem.Effect) Stmt {
	return &Comment{
		Text:       "untranslated: " + sem.FormatEffect(effect),
		EffectKind: semanticEffectKind(effect),
		Failures:   unsupportedEffectFailures(effect),
	}
}

// semanticEffectKind returns the stable diagnostic name for an effect type.
func semanticEffectKind(effect sem.Effect) string {
	switch effect.(type) {
	case *sem.Assign:
		return "assign"
	case *sem.CallEffect:
		return "call"
	case *sem.Branch:
		return "branch"
	case *sem.TableJump:
		return "tablejump"
	case *sem.Jump:
		return "jump"
	case *sem.Return:
		return "return"
	case *sem.RawEffect:
		return "raw-effect"
	default:
		return fmt.Sprintf("%T", effect)
	}
}

// unsupportedEffectFailures returns the semantic nodes and paths that cannot
// be represented by the current low-level IR.
func unsupportedEffectFailures(effect sem.Effect) []LowerFailure {
	var failures []LowerFailure
	switch e := effect.(type) {
	case *sem.Assign:
		collectUnsupportedExpr(e.Dst, "assign.dst", &failures)
		collectUnsupportedExpr(e.Src, "assign.src", &failures)
	case *sem.CallEffect:
		if e.Call != nil {
			collectUnsupportedExpr(e.Call.Target, "call.target", &failures)
			for i, arg := range e.Call.Args {
				collectUnsupportedExpr(arg, fmt.Sprintf("call.arg[%d]", i), &failures)
			}
		}
		if _, definition := e.Result.(*sem.CallResult); !definition {
			collectUnsupportedExpr(e.Result, "call.result", &failures)
		}
	case *sem.Branch:
		collectUnsupportedExpr(e.Cond, "branch.cond", &failures)
	case *sem.TableJump:
		collectUnsupportedExpr(e.Index, "tablejump.index", &failures)
	case *sem.Return:
		collectUnsupportedExpr(e.Value, "return.value", &failures)
	case *sem.RawEffect:
		failures = append(failures, LowerFailure{Kind: "raw-effect", Path: "effect"})
	default:
		failures = append(failures, LowerFailure{Kind: fmt.Sprintf("%T", effect), Path: "effect"})
	}
	return failures
}

// collectUnsupportedExpr records unsupported nodes using the same support
// boundary as lowerExpr.
func collectUnsupportedExpr(expr sem.Expr, path string, failures *[]LowerFailure) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *sem.Local, *sem.Global, *sem.FunctionRef, *sem.Temp, *sem.Const,
		*sem.StringLiteral, *sem.FloatConst, *sem.SymbolRef, *sem.SizeOf:
		return
	case *sem.ResourceID:
		collectUnsupportedExpr(e.Value, path+".value", failures)
	case *sem.Unary:
		if _, _, ok := lowerUnaryOp(e.Op); !ok {
			*failures = append(*failures, LowerFailure{Kind: "unary-op", Path: path})
			return
		}
		collectUnsupportedExpr(e.X, path+".operand", failures)
	case *sem.Binary:
		if _, ok := lowerBinaryOp(e.Op); !ok {
			*failures = append(*failures, LowerFailure{Kind: "binary-op", Path: path})
			return
		}
		collectUnsupportedExpr(e.LHS, path+".lhs", failures)
		collectUnsupportedExpr(e.RHS, path+".rhs", failures)
	case *sem.Byte:
		collectUnsupportedExpr(e.Parent, path+".parent", failures)
		collectUnsupportedExpr(e.Value, path+".value", failures)
	case *sem.Cast:
		collectUnsupportedExpr(e.Value, path+".value", failures)
	case *sem.ArrayIndex:
		collectUnsupportedExpr(e.Base, path+".base", failures)
		collectUnsupportedExpr(e.Index, path+".index", failures)
	case *sem.FieldAccess:
		collectUnsupportedExpr(e.Base, path+".base", failures)
	case *sem.Compare:
		if _, ok := lowerCompareOp(e.Op); !ok {
			*failures = append(*failures, LowerFailure{Kind: "compare-op", Path: path})
			return
		}
		collectUnsupportedExpr(e.LHS, path+".lhs", failures)
		collectUnsupportedExpr(e.RHS, path+".rhs", failures)
	case *sem.Cond:
		collectUnsupportedExpr(e.Cond, path+".cond", failures)
		collectUnsupportedExpr(e.Then, path+".then", failures)
		collectUnsupportedExpr(e.Else, path+".else", failures)
	case *sem.SignExtend:
		collectUnsupportedExpr(e.Parent, path+".parent", failures)
	case *sem.Call:
		collectUnsupportedExpr(e.Target, path+".target", failures)
		for i, arg := range e.Args {
			collectUnsupportedExpr(arg, fmt.Sprintf("%s.arg[%d]", path, i), failures)
		}
	case *sem.Word, *sem.FarPointer:
		var parent sem.Expr
		switch value := e.(type) {
		case *sem.Word:
			parent = value.Parent
		case *sem.FarPointer:
			parent = value.Parent
		}
		collectUnsupportedExpr(parent, path+".parent", failures)
	case *sem.PointerOffset:
		collectUnsupportedExpr(e.Pointer, path+".pointer", failures)
		collectUnsupportedExpr(e.Offset, path+".offset", failures)
	case *sem.Deref:
		if _, failure := derefAccess(e); failure != "" {
			*failures = append(*failures, LowerFailure{Kind: failure, Path: path})
			return
		}
		collectUnsupportedExpr(e.Pointer, path+".pointer", failures)
	case *sem.AddressOf:
		if deref, ok := e.Target.(*sem.Deref); ok {
			if _, failure := derefAddressType(e, deref); failure != "" {
				*failures = append(*failures, LowerFailure{Kind: failure, Path: path})
				return
			}
		}
		collectUnsupportedExpr(e.Target, path+".target", failures)
	case *sem.Part:
		if slice, ok := scalarArraySlice(e); ok {
			collectUnsupportedExpr(slice, path, failures)
			return
		}
		if e.Width != 2 || e.ByteOff != 0 && e.ByteOff != 2 {
			*failures = append(*failures, LowerFailure{Kind: "part", Path: path})
			return
		}
		collectUnsupportedExpr(e.Base, path+".base", failures)
	case *sem.CallResult:
		*failures = append(*failures, LowerFailure{Kind: "call-result", Path: path})
	case *sem.Words:
		*failures = append(*failures, LowerFailure{Kind: "words", Path: path})
	case *sem.Merge:
		*failures = append(*failures, LowerFailure{Kind: "merge", Path: path})
	case *sem.RawValue:
		*failures = append(*failures, LowerFailure{Kind: "raw-value", Path: path})
	case *sem.RawMemory:
		*failures = append(*failures, LowerFailure{Kind: "raw-memory", Path: path})
	case *sem.Memory:
		*failures = append(*failures, LowerFailure{Kind: "memory", Path: path})
	case *sem.Register:
		*failures = append(*failures, LowerFailure{Kind: "register", Path: path})
	default:
		*failures = append(*failures, LowerFailure{Kind: fmt.Sprintf("%T", expr), Path: path})
	}
}

// blockLabel returns the rendered label for a CFG block ID.
func (l *lowerer) blockLabel(id machine.BlockID) string {
	if l.cfg != nil {
		if block := l.cfg.Block(id); block != nil {
			return block.Label
		}
	}
	return id.String()
}

func (l *lowerer) lowerExpr(expr sem.Expr) (Expr, bool) {
	switch e := expr.(type) {
	case nil:
		return nil, false
	case *sem.Local:
		return &Var{Name: e.Name}, true
	case *sem.Global:
		return &Var{Name: e.Name}, true
	case *sem.FunctionRef:
		return &Var{Name: e.Name}, true
	case *sem.Temp:
		l.addTemp(e)
		return &Var{Name: e.Name}, true
	case *sem.Const:
		text := ""
		if formatted := sem.FormatExpr(e); formatted != fmt.Sprintf("0x%x", e.U64) {
			text = formatted
		}
		return &IntConst{Value: e.U64, Text: text}, true
	case *sem.StringLiteral:
		return &StringConst{Value: e.Text}, true
	case *sem.ResourceID:
		v, ok := l.lowerExpr(e.Value)
		return &Macro{Name: "MAKEINTRESOURCE", Args: []Expr{v}}, ok
	case *sem.FloatConst:
		return &FloatConst{Value: e.F64}, true
	case *sem.SizeOf:
		return &SizeOf{Type: typeinfo.TypeDecl(e.Type, "")}, true
	case *sem.Unary:
		x, ok := l.lowerExpr(e.X)
		if !ok {
			return nil, false
		}
		op, postfix, ok := lowerUnaryOp(e.Op)
		if !ok {
			return nil, false
		}
		return &Unary{Op: op, X: x, Postfix: postfix}, true
	case *sem.Binary:
		lhs, ok1 := l.lowerExpr(e.LHS)
		rhs, ok2 := l.lowerExpr(e.RHS)
		op, ok3 := lowerBinaryOp(e.Op)
		if !ok1 || !ok2 || !ok3 {
			return nil, false
		}
		return byteBinary(e, op, narrowShiftOperand(e, lhs), rhs), true
	case *sem.Byte:
		parent, ok := l.lowerExpr(e.Parent)
		if !ok {
			return nil, false
		}
		name := "LOBYTE"
		if e.Part == machine.ByteHigh {
			name = "HIBYTE"
		}
		if e.Value == nil {
			return &Macro{Name: name, Args: []Expr{parent}}, true
		}
		value, ok := l.lowerExpr(e.Value)
		if !ok {
			return nil, false
		}
		typ := e.Parent.ExprType()
		if typ.Kind() != typeinfo.KInt || (typ.Bytes() != 2 && typ.Bytes() != 4 && typ.Bytes() != 8) {
			return nil, false
		}
		offset := 0
		if e.Part == machine.ByteHigh {
			offset = 1
		}
		return scalarReplacement(parent, value, typ, offset, 1), true
	case *sem.Cast:
		v, ok := l.lowerExpr(e.Value)
		if !ok {
			return nil, false
		}
		return &Cast{Type: e.To, Value: v}, true
	case *sem.ArrayIndex:
		base, ok1 := l.lowerExpr(e.Base)
		idx, ok2 := l.lowerExpr(e.Index)
		if !ok1 || !ok2 {
			return nil, false
		}
		return &Index{Base: base, Index: idx}, true
	case *sem.FieldAccess:
		base, ok := l.lowerExpr(e.Base)
		if !ok {
			return nil, false
		}
		_, ptr := typeinfo.UnwrapPointer(e.Base.ExprType())
		return &Field{Base: base, Name: e.Field.Name, Pointer: ptr}, true
	case *sem.SymbolRef:
		if scratch := scratchSymbolRoot(e.Path); scratch != nil {
			l.addScratch(scratch)
		}
		return &Var{Name: e.Path.String()}, true
	case *sem.Cond:
		cond, ok1 := l.lowerExpr(e.Cond)
		then, ok2 := l.lowerExpr(e.Then)
		els, ok3 := l.lowerExpr(e.Else)
		if !ok1 || !ok2 || !ok3 {
			return nil, false
		}
		return &Cond{Cond: cond, Then: then, Else: els}, true
	case *sem.Compare:
		lhs, ok1 := l.lowerExpr(e.LHS)
		rhs, ok2 := l.lowerExpr(e.RHS)
		op, ok3 := lowerCompareOp(e.Op)
		if !ok1 || !ok2 || !ok3 {
			return nil, false
		}
		return &Binary{Op: op, LHS: lhs, RHS: rhs}, true
	case *sem.SignExtend:
		v, ok := l.lowerExpr(e.Parent)
		if !ok {
			return nil, false
		}
		// A declared signed value of the source width needs no casts when
		// the destination is a signed C int, because integer promotion
		// already sign-extends it.
		if signExtendsImplicitly(e, v) {
			return v, true
		}
		// Interpret the source bits as signed before widening. A cast only
		// to the destination type turns an unsigned byte 0xe7 into +231,
		// whereas CBW followed by CWD produces -25. RawLoad16 also returns
		// unsigned bits, regardless of the semantic parent type.
		v = &Cast{Type: typeinfo.TypeDecl(typeinfo.IntForWidth(e.FromBits/8), ""), Value: v}
		return &Cast{Type: typeinfo.TypeDecl(e.ExprType(), ""), Value: v}, true
	case *sem.Call:
		var target Expr
		var ok bool
		if e.Target != nil {
			target, ok = l.lowerExpr(e.Target)
		} else if e.Function != nil {
			target, ok = &Var{Name: e.Function.Name}, true
		}
		if !ok {
			return nil, false
		}
		args := make([]Expr, 0, len(e.Args))
		for _, a := range e.Args {
			arg, aok := l.lowerExpr(a)
			if !aok {
				return nil, false
			}
			args = append(args, arg)
		}
		if e.Function != nil && e.Function.Macro {
			return &Macro{Name: e.Function.Name, Args: args}, true
		}
		return &Call{Target: target, Args: args}, true
	case *sem.Word:
		parent, ok := l.lowerExpr(e.Parent)
		if !ok {
			return nil, false
		}
		name := "LOWORD"
		switch e.Part {
		case machine.WordHigh:
			name = "HIWORD"
		case machine.WordSignHigh:
			name = "SIGNHIWORD"
		}
		return &Macro{Name: name, Args: []Expr{parent}}, true
	case *sem.FarPointer:
		parent, ok := l.lowerExpr(e.Parent)
		if !ok {
			return nil, false
		}
		name := "FAROFF"
		if e.Part == machine.FarPointerSegment {
			name = "FARSEG"
		}
		return &Macro{Name: name, Args: []Expr{parent}}, true
	case *sem.PointerOffset:
		ptr, ok1 := l.lowerExpr(e.Pointer)
		off, ok2 := l.lowerExpr(e.Offset)
		if !ok1 || !ok2 {
			return nil, false
		}
		return &PointerOffset{Pointer: ptr, Offset: off, Type: nonBytePointer(e.TypeInfo)}, true
	case *sem.Deref:
		access, failure := derefAccess(e)
		if failure != "" {
			return nil, false
		}
		ptr, ok := l.lowerExpr(e.Pointer)
		if !ok {
			return nil, false
		}
		switch access.form {
		case derefIndex:
			return &Index{Base: ptr, Index: &IntConst{Value: uint64(access.index), Text: fmt.Sprint(access.index)}}, true
		case derefRaw:
			return &Deref{Pointer: ptr, ByteOff: e.ByteOff, Type: access.typ}, true
		}
		return &Deref{Pointer: ptr}, true
	case *sem.AddressOf:
		if base, ok := addressOfArrayBase(e); ok {
			return l.lowerExpr(base)
		}
		if base, ok := addressOfZeroIndexArrayBase(e); ok {
			return l.lowerExpr(base)
		}
		// An element step from a pointer is ordinary C pointer arithmetic.
		if index, ok := e.Target.(*sem.ArrayIndex); ok && typeinfo.IsPointer(index.Base.ExprType()) {
			op, stepsExpr := "+", index.Index
			if neg, ok := stepsExpr.(*sem.Unary); ok && neg.Op == sem.OpNeg {
				op, stepsExpr = "-", neg.X
			}
			base, ok1 := l.lowerExpr(index.Base)
			steps, ok2 := l.lowerExpr(stepsExpr)
			if !ok1 || !ok2 {
				return nil, false
			}
			return &Binary{Op: op, LHS: base, RHS: steps}, true
		}
		// The address of a dereference is its pointer displaced by raw bytes,
		// typed as the address declares.
		if deref, ok := e.Target.(*sem.Deref); ok {
			typ, failure := derefAddressType(e, deref)
			if failure != "" {
				return nil, false
			}
			ptr, ok := l.lowerExpr(deref.Pointer)
			if !ok || deref.ByteOff == 0 {
				return ptr, ok
			}
			return rawAddress(ptr, deref.ByteOff, typ), true
		}
		target, ok := l.lowerExpr(e.Target)
		if !ok {
			return nil, false
		}
		return &AddressOf{Target: target}, true
	case *sem.Part:
		if slice, ok := scalarArraySlice(e); ok {
			return l.lowerExpr(slice)
		}
		base, ok := l.lowerExpr(e.Base)
		if !ok {
			return nil, false
		}
		if e.Width == 1 && e.ByteOff >= 0 && e.ByteOff < e.Base.ExprType().Bytes() && e.Base.ExprType().Bytes() <= 4 {
			if e.Base.ExprType().Bytes() == 4 {
				word := "LOWORD"
				if e.ByteOff >= 2 {
					word = "HIWORD"
				}
				base = &Macro{Name: word, Args: []Expr{base}}
			}
			name := "LOBYTE"
			if e.ByteOff%2 != 0 {
				name = "HIBYTE"
			}
			return &Macro{Name: name, Args: []Expr{base}}, true
		}
		if e.Width == 2 && e.ByteOff == 0 {
			return &Macro{Name: "LOWORD", Args: []Expr{base}}, true
		}
		if e.Width == 2 && e.ByteOff == 2 {
			return &Macro{Name: "HIWORD", Args: []Expr{base}}, true
		}
		return nil, false
	case *sem.Words:
		if len(e.Words) != 2 {
			return nil, false
		}
		hi, hiOK := l.lowerExpr(e.Words[0])
		lo, loOK := l.lowerExpr(e.Words[1])
		if !hiOK || !loOK {
			return nil, false
		}
		return &Binary{Op: "|",
			LHS: &Binary{Op: "<<", LHS: &Cast{Type: "uint32_t", Value: &Cast{Type: "uint16_t", Value: hi}}, RHS: &IntConst{Value: 16}},
			RHS: &Cast{Type: "uint16_t", Value: lo},
		}, true
	case *sem.CallResult, *sem.Merge, *sem.RawValue, *sem.RawMemory, *sem.Memory:
		return nil, false
	default:
		return nil, false
	}
}

// addressOfArrayBase returns the array base when address-of is typed as a
// compatible pointer and C would decay the array to that pointer.
func addressOfArrayBase(expr *sem.AddressOf) (sem.Expr, bool) {
	array, ok := expr.Target.ExprType().(*typeinfo.Array)
	if !ok {
		return nil, false
	}
	ptr, ok := expr.TypeInfo.(*typeinfo.Pointer)
	if !ok {
		return nil, false
	}
	if ptr.IsCStringPointer() && array.IsCStringArray() {
		return expr.Target, true
	}
	if typeinfo.IsCallCompatible(ptr.Elem, array.Elem) {
		return expr.Target, true
	}
	return nil, false
}

// addressOfZeroIndexArrayBase returns the array base for &array[0].
func addressOfZeroIndexArrayBase(expr *sem.AddressOf) (sem.Expr, bool) {
	index, ok := expr.Target.(*sem.ArrayIndex)
	if !ok || !semConstExprEquals(index.Index, 0) {
		return nil, false
	}
	if _, ok := index.Base.ExprType().(*typeinfo.Array); !ok {
		return nil, false
	}
	return index.Base, true
}

// semConstExprEquals reports whether expr is a semantic constant with value.
func semConstExprEquals(expr sem.Expr, value uint64) bool {
	c, ok := expr.(*sem.Const)
	return ok && c.U64 == value
}

func (l *lowerer) addTemp(t *sem.Temp) {
	if l.tempSeen[t.Name] {
		return
	}
	l.tempSeen[t.Name] = true
	l.temps = append(l.temps, Local{Name: t.Name, Type: t.ExprType()})
}

// addScratch records a surviving synthetic scratch symbol as an IR local.
func (l *lowerer) addScratch(s *symresolve.SymbolScratch) {
	name := s.String()
	if index, ok := l.scratch[name]; ok {
		if l.temps[index].Type.Bytes() < s.Type().Bytes() {
			l.temps[index].Type = s.Type()
		}
		return
	}
	l.scratch[name] = len(l.temps)
	l.temps = append(l.temps, Local{Name: name, Type: s.Type()})
}

// scratchSymbolRoot returns the synthetic scratch root of a symbol path.
func scratchSymbolRoot(path symresolve.SymbolPath) *symresolve.SymbolScratch {
	for {
		switch p := path.(type) {
		case *symresolve.SymbolScratch:
			return p
		case *symresolve.SymbolOffset:
			path = p.Base
		case *symresolve.SymbolField:
			path = p.Base
		case *symresolve.SymbolBitfield:
			path = p.Base
		default:
			return nil
		}
	}
}

// lowerUnaryOp returns the C operator for op and whether it is written
// after its operand.
func lowerUnaryOp(op sem.Op) (string, bool, bool) {
	switch op {
	case sem.OpNeg:
		return "-", false, true
	case sem.OpNot:
		return "~", false, true
	case sem.OpPostInc:
		return "++", true, true
	case sem.OpPostDec:
		return "--", true, true
	default:
		return "", false, false
	}
}
func lowerBinaryOp(op sem.Op) (string, bool) {
	switch op {
	case sem.OpAdd:
		return "+", true
	case sem.OpSub:
		return "-", true
	case sem.OpMul:
		return "*", true
	case sem.OpDiv:
		return "/", true
	case sem.OpMod:
		return "%", true
	case sem.OpAnd:
		return "&", true
	case sem.OpOr:
		return "|", true
	case sem.OpXor:
		return "^", true
	case sem.OpShl:
		return "<<", true
	case sem.OpShr, sem.OpSar:
		return ">>", true
	default:
		return "", false
	}
}

// signExtendsImplicitly reports whether C integer promotion of the lowered
// value v reproduces the sign extension e. The value must be a declared
// variable, field, element, or call result, or a typed raw load, whose type is
// a signed integer exactly FromBits wide, and the destination must be a signed
// integer no wider than int. Arithmetic parents are excluded because their
// casts preserve 16-bit wraparound. A plain char source counts as signed: the
// original MSC build and the native build (-fsigned-char) both sign it.
func signExtendsImplicitly(e *sem.SignExtend, v Expr) bool {
	var from typeinfo.Type
	switch p := v.(type) {
	case *Deref:
		from = p.Type
		if from == nil {
			// a plain *p reads the pointee's declared type
			if deref, ok := e.Parent.(*sem.Deref); ok {
				from = deref.ExprType()
			}
		}
	case *Var, *Field, *Index, *Call:
		switch e.Parent.(type) {
		case *sem.Local, *sem.Global, *sem.FieldAccess, *sem.ArrayIndex, *sem.Deref, *sem.Call, *sem.CallResult:
			from = e.Parent.ExprType()
		}
	}
	src, ok := from.(*typeinfo.Primitive)
	if !ok || src.TypeKind != typeinfo.KInt || !src.Signed && src.Name != "char" || src.Size*8 != e.FromBits {
		return false
	}
	dst, ok := e.ExprType().(*typeinfo.Primitive)
	return ok && dst.TypeKind == typeinfo.KInt && dst.Signed && dst.Name != "char" && dst.Size <= 4
}

func lowerCompareOp(op sem.CompareOp) (string, bool) {
	switch op {
	case sem.CompareEQ:
		return "==", true
	case sem.CompareNE:
		return "!=", true
	case sem.CompareLT, sem.CompareULT:
		return "<", true
	case sem.CompareLE, sem.CompareULE:
		return "<=", true
	case sem.CompareGT, sem.CompareUGT:
		return ">", true
	case sem.CompareGE, sem.CompareUGE:
		return ">=", true
	default:
		return "", false
	}
}

// byteBinary lowers a binary operation. Semantic pointer arithmetic counts
// bytes, so for pointees wider than a byte, pointer adjustments and
// differences are written on byte pointers rather than scaled by C.
func byteBinary(e *sem.Binary, op string, lhs, rhs Expr) Expr {
	lhsElem, lhsPointer := pointerElemBytes(e.LHS.ExprType())
	rhsElem, rhsPointer := pointerElemBytes(e.RHS.ExprType())
	lhsInt, rhsInt := e.LHS.ExprType().Kind() == typeinfo.KInt, e.RHS.ExprType().Kind() == typeinfo.KInt
	switch {
	case e.Op == sem.OpSub && lhsPointer && rhsPointer && (lhsElem != 1 || rhsElem != 1):
		return &Binary{Op: "-", LHS: &Cast{Type: "uint8_t *", Value: lhs}, RHS: &Cast{Type: "uint8_t *", Value: rhs}}
	case e.Op == sem.OpAdd && rhsPointer && lhsInt && rhsElem != 1:
		return &PointerOffset{Pointer: rhs, Offset: lhs, Type: nonBytePointer(e.RHS.ExprType())}
	case (e.Op == sem.OpAdd || e.Op == sem.OpSub) && lhsPointer && rhsInt && lhsElem != 1:
		if e.Op == sem.OpSub {
			rhs = &Unary{Op: "-", X: rhs}
		}
		return &PointerOffset{Pointer: lhs, Offset: rhs, Type: nonBytePointer(e.LHS.ExprType())}
	}
	return &Binary{Op: op, LHS: lhs, RHS: rhs}
}

// narrowShiftOperand casts the left operand of a 16-bit right shift to the
// machine register type. C promotes 16-bit operands to int, so without the cast
// a left-shifted operand keeps high bits the machine shifted out, SAR of an
// unsigned operand does not sign extend, and SHR of a negative signed operand
// shifts in ones.
func narrowShiftOperand(e *sem.Binary, lhs Expr) Expr {
	if e.Op != sem.OpShr && e.Op != sem.OpSar {
		return lhs
	}
	signed := e.Op == sem.OpSar
	operand := e.LHS
	if shl, ok := operand.(*sem.Binary); ok {
		if shl.Op != sem.OpShl {
			return lhs
		}
		operand = shl.LHS
	}
	typ := operand.ExprType()
	if typ == nil || typ.Kind() != typeinfo.KInt || typ.Bytes() != 2 {
		return lhs
	}
	if _, ok := operand.(*sem.Unary); ok {
		return lhs
	}
	if operand == e.LHS {
		prim, ok := typ.(*typeinfo.Primitive)
		if !ok || prim.Signed == signed {
			return lhs
		}
	}
	if signed {
		return &Cast{Type: "int16_t", Value: lhs}
	}
	return &Cast{Type: "uint16_t", Value: lhs}
}

// pointerElemBytes returns the pointee size of a pointer type.
func pointerElemBytes(typ typeinfo.Type) (int, bool) {
	pointer, ok := typ.(*typeinfo.Pointer)
	if !ok {
		return 0, false
	}
	return pointer.Elem.Bytes(), true
}

// nonBytePointer returns a pointer type that must be restored after byte
// arithmetic, or nil for byte and void pointers that need no conversion.
func nonBytePointer(typ typeinfo.Type) typeinfo.Type {
	pointer, ok := typ.(*typeinfo.Pointer)
	if !ok || typeinfo.Equals(pointer.Elem, typeinfo.U8) || pointer.Elem.Kind() == typeinfo.KVoid {
		return nil
	}
	return pointer
}

// derefAddressType returns the pointer type for the address of a dereference:
// nil when no conversion is needed. An address typed as something other than
// a pointer, or at offset zero as a pointer to a different element type than
// the dereferenced one (void excepted), is reported instead of choosing either
// type. Near and far classes are not compared: that conversion is implicit.
func derefAddressType(address *sem.AddressOf, deref *sem.Deref) (typeinfo.Type, string) {
	if _, failure := derefAccess(deref); failure != "" {
		return nil, failure
	}
	want, ok := address.TypeInfo.(*typeinfo.Pointer)
	if !ok {
		return nil, "address-type-conflict"
	}
	pointer, ok := deref.Pointer.ExprType().(*typeinfo.Pointer)
	if deref.ByteOff == 0 && want.Elem.Kind() != typeinfo.KVoid && (!ok || !typeinfo.Equals(want.Elem, pointer.Elem)) {
		return nil, "address-type-conflict"
	}
	return nonBytePointer(want), ""
}

// derefForm selects how a semantic dereference is written in C.
type derefForm int

const (
	// derefPointee reads the pointer's own pointee.
	derefPointee derefForm = iota
	// derefIndex reads a whole scalar element at an aligned displacement.
	derefIndex
	// derefRaw reads a typed value at a raw byte displacement.
	derefRaw
)

// derefLowering describes the C access chosen for a semantic dereference.
type derefLowering struct {
	form  derefForm
	typ   typeinfo.Type
	index int
}

// derefAccess chooses a width-correct C access for a dereference. Byte
// displacements are never applied through C pointer arithmetic on the pointee
// type, and an unresolved offset inside an aggregate pointee is rejected
// because its original Win16 layout need not match the native struct.
func derefAccess(e *sem.Deref) (derefLowering, string) {
	var elem typeinfo.Type
	switch typ := e.Pointer.ExprType().(type) {
	case *typeinfo.Pointer:
		elem = typ.Elem
	case *typeinfo.Array:
		elem = typ.Elem
	default:
		return derefLowering{}, "unknown-pointer-type"
	}
	access := e.TypeInfo
	if access == nil || access.Bytes() != e.Width {
		return derefLowering{}, "unknown-access-type"
	}
	size := elem.Bytes()
	sameRepresentation := typeinfo.Equals(elem, access) ||
		elem.Kind() == typeinfo.KInt && access.Kind() == typeinfo.KInt && size == e.Width
	if e.ByteOff == 0 && sameRepresentation {
		return derefLowering{form: derefPointee}, ""
	}
	switch elem.Kind() {
	case typeinfo.KStruct, typeinfo.KUnion, typeinfo.KArray:
		if size <= 0 || e.ByteOff < size && e.ByteOff+e.Width > 0 {
			return derefLowering{}, "original-layout-offset"
		}
	}
	if sameRepresentation && size > 0 && e.ByteOff%size == 0 {
		return derefLowering{form: derefIndex, index: e.ByteOff / size}, ""
	}
	if access.Kind() != typeinfo.KInt {
		return derefLowering{}, "unknown-access-type"
	}
	return derefLowering{form: derefRaw, typ: access}, ""
}

// CaseConst returns the constant for case value v of the table, named by the
// first of its enums with a member of that value, or written as a character
// literal when the table switches on a printable char.
func (t *TableJump) CaseConst(v int64) *IntConst {
	if t.Char && v >= 0 && sem.IsCharLiteralValue(uint64(v)) {
		return &IntConst{Value: uint64(v), Text: sem.FormatExpr(&sem.Const{TypeInfo: typeinfo.I16, U64: uint64(v), Char: true})}
	}
	for _, enumType := range t.Enums {
		for _, member := range enumType.Values {
			if member.Value == int(v) || member.Value == enumType.SignExtend(int(v)) {
				return &IntConst{Value: uint64(v), Text: member.Name}
			}
		}
	}
	for _, enumType := range t.Enums {
		if ch, ok := enumType.CharCode(int(v)); ok {
			return &IntConst{Value: uint64(v), Text: sem.FormatExpr(&sem.Const{TypeInfo: typeinfo.I16, U64: uint64(ch), Char: true})}
		}
	}
	return &IntConst{Value: uint64(v), Text: strconv.FormatInt(v, 10)}
}
