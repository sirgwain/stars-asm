package stars

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/sirgwain/stars-asm/dasm/stars/asm"
	"github.com/sirgwain/stars-asm/dasm/stars/symresolve"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

type sourceLocationExport struct {
	File   string `json:"file"`
	Line   uint16 `json:"line"`
	Tagged *bool  `json:"tagged,omitempty"`
}

type switchTargetExport struct {
	RawAddr string                `json:"rawAddr,omitempty"`
	Addr    string                `json:"addr"`
	Src     *sourceLocationExport `json:"src,omitempty"`
}

type switchCaseExport struct {
	Value   int                   `json:"value"`
	Addr    string                `json:"addr"`
	Src     *sourceLocationExport `json:"src,omitempty"`
	Default bool                  `json:"default,omitempty"`
}

type switchExport struct {
	dispatchOff uint32
	Addr        string                `json:"addr"`
	Kind        string                `json:"kind"`
	Operand     string                `json:"operand"`
	OperandVar  string                `json:"operandVar,omitempty"`
	Bias        int                   `json:"bias"`
	Default     switchTargetExport    `json:"default"`
	Cases       []switchCaseExport    `json:"cases"`
	SrcLine     *sourceLocationExport `json:"srcLine,omitempty"`
	MultiLine   bool                  `json:"multiLine,omitempty"`
}

// targetSourceLocation finds the first source tag on a decoded instruction at or after a target.
func targetSourceLocation(insts []asm.DecodedInst, tags []sourceTag, off uint32) *sourceLocationExport {
	for _, tag := range tags {
		if tag.off < off {
			continue
		}
		i, found := slices.BinarySearchFunc(insts, tag.off, func(inst asm.DecodedInst, addr uint32) int {
			return cmp.Compare(inst.Off, addr)
		})
		if !found || insts[i].Op == asm.OpDW {
			continue
		}
		src := &sourceLocationExport{File: tag.file, Line: tag.line}
		if tag.off != off {
			tagged := false
			src.Tagged = &tagged
		}
		return src
	}
	return nil
}

// switchOperand resolves a dispatch operand through register loads and incoming direct jumps.
func switchOperand(sdb *typeinfo.SymbolDB, res *symresolve.Resolver, fn *typeinfo.Function, insts []asm.DecodedInst, start int, operand asm.Operand, depth int) (string, string) {
	raw := operand.String()
	if depth > 12 {
		return raw, ""
	}
	if operand.Kind == asm.OKMem && operand.Mem.Base == asm.RegBP {
		if local, ok := res.ResolveLocal(fn, insts[start].Off, operand.Mem.Disp); ok && local.FieldOff == 0 {
			return local.String(), local.String()
		}
	}
	if operand.Kind == asm.OKMem && operand.Mem.Direct && (operand.Mem.SegOverride == asm.RegNone || operand.Mem.SegOverride == asm.RegDS) {
		if global, ok := res.ResolveGlobal(uint16(sdb.DGroupFrame), uint32(uint16(operand.Mem.Disp))); ok && global.Exact() {
			return global.String(), global.String()
		}
	}
	if operand.Kind != asm.OKReg {
		return raw, ""
	}
	// An unconditional predecessor supplies the dispatcher value when the
	// compiler places dispatch code after the case bodies.
	for j, inst := range insts {
		if inst.Op == asm.OpJMP && inst.Target == int32(insts[start].Off) && j != start {
			expr, name := switchOperand(sdb, res, fn, insts, j, operand, depth+1)
			if name != "" {
				return expr, name
			}
		}
	}
	for j := start - 1; j >= 0 && start-j <= 24; j-- {
		inst := insts[j]
		if inst.Op == asm.OpJMP || inst.Op == asm.OpRET || inst.Op == asm.OpRETF {
			break
		}
		if inst.Dst.Kind != asm.OKReg || inst.Dst.Reg != operand.Reg {
			continue
		}
		if inst.Op == asm.OpMOV {
			expr, name := switchOperand(sdb, res, fn, insts, j, inst.Src, depth+1)
			return raw + " <- " + expr, name
		}
		if inst.Op == asm.OpCMP {
			continue
		}
		break
	}
	return raw, ""
}

// resolveSwitchDefault follows unconditional jump stubs while preserving the raw branch target.
func resolveSwitchDefault(insts []asm.DecodedInst, tags []sourceTag, off uint32) (switchTargetExport, error) {
	raw := off
	seen := make(map[uint32]bool)
	for {
		if seen[off] {
			return switchTargetExport{}, fmt.Errorf("default jump cycle at %04x", off)
		}
		seen[off] = true
		i, found := slices.BinarySearchFunc(insts, off, func(inst asm.DecodedInst, addr uint32) int { return int(inst.Off) - int(addr) })
		if !found || insts[i].Op != asm.OpJMP || insts[i].Target < 0 {
			break
		}
		off = uint32(insts[i].Target)
	}
	target := switchTargetExport{Addr: fmt.Sprintf("%04x", off), Src: targetSourceLocation(insts, tags, off)}
	if raw != off {
		target.RawAddr = fmt.Sprintf("%04x", raw)
	}
	return target, nil
}

// exportSwitches exports jump tables and equality chains with original source evidence.
func exportSwitches(sdb *typeinfo.SymbolDB, res *symresolve.Resolver, fn *typeinfo.Function, decoded *asm.DecodedFunc, tags []sourceTag) ([]switchExport, error) {
	insts := decoded.Instrs
	switches := make([]switchExport, 0)
	for i, inst := range insts {
		if inst.Op != asm.OpJMP || inst.Target >= 0 || inst.Src.Kind != asm.OKMem || i+1 >= len(insts) || insts[i+1].Op != asm.OpDW {
			continue
		}
		cmpIdx, guardIdx := -1, -1
		for j := i - 1; j >= 0 && i-j <= 8; j-- {
			if insts[j].Op == asm.OpJcc && (strings.EqualFold(insts[j].Mnemonic, "JA") || strings.EqualFold(insts[j].Mnemonic, "JBE")) && j > 0 && insts[j-1].Op == asm.OpCMP && insts[j-1].Src.Kind == asm.OKImm {
				cmpIdx, guardIdx = j-1, j
				break
			}
		}
		if cmpIdx < 0 {
			return nil, fmt.Errorf("%s table at %04x has no recognized unsigned bounds check", fn.Name, inst.Off)
		}
		first, bias := cmpIdx, 0
		if cmpIdx > 0 {
			prev := insts[cmpIdx-1]
			if (prev.Op == asm.OpSUB || prev.Op == asm.OpADD) && prev.Dst.Kind == asm.OKReg && prev.Dst.Reg == insts[cmpIdx].Dst.Reg && prev.Src.Kind == asm.OKImm {
				first = cmpIdx - 1
				bias = int(int16(prev.Src.Imm))
				if prev.Op == asm.OpADD {
					bias = -bias
				}
			}
		}
		guard := insts[guardIdx]
		if strings.EqualFold(guard.Mnemonic, "JBE") {
			if guardIdx+1 >= len(insts) || insts[guardIdx+1].Op != asm.OpJMP || insts[guardIdx+1].Target < 0 {
				return nil, fmt.Errorf("%s table at %04x has no default jump after JBE", fn.Name, inst.Off)
			}
			guard = insts[guardIdx+1]
		}
		if guard.Target < 0 {
			return nil, fmt.Errorf("%s table at %04x has unresolved default", fn.Name, inst.Off)
		}
		defaultTarget, err := resolveSwitchDefault(insts, tags, uint32(guard.Target))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fn.Name, err)
		}
		expr, name := switchOperand(sdb, res, fn, insts, first, insts[cmpIdx].Dst, 0)
		sw := switchExport{dispatchOff: inst.Off, Addr: fmt.Sprintf("%04x", insts[first].Off), Kind: "table", Operand: expr, OperandVar: name, Bias: bias, Default: defaultTarget, Cases: make([]switchCaseExport, 0)}
		for j := i + 1; j < len(insts) && insts[j].Op == asm.OpDW; j++ {
			entry := insts[j]
			if entry.Target < 0 {
				return nil, fmt.Errorf("%s table word at %04x has unresolved target", fn.Name, entry.Off)
			}
			sw.Cases = append(sw.Cases, switchCaseExport{Value: bias + j - i - 1, Addr: fmt.Sprintf("%04x", entry.Target), Src: targetSourceLocation(insts, tags, uint32(entry.Target)), Default: fmt.Sprintf("%04x", entry.Target) == defaultTarget.Addr || entry.Target == guard.Target})
		}
		if len(sw.Cases) != int(insts[cmpIdx].Src.Imm)+1 {
			return nil, fmt.Errorf("%s table at %04x: %d entries, bounds require %d", fn.Name, inst.Off, len(sw.Cases), int(insts[cmpIdx].Src.Imm)+1)
		}
		switches = append(switches, sw)
	}
	chains, err := exportCompareChains(sdb, res, fn, insts, tags)
	if err != nil {
		return nil, err
	}
	switches = append(switches, chains...)
	slices.SortFunc(switches, func(a, b switchExport) int { return strings.Compare(a.Addr, b.Addr) })
	return switches, nil
}

// containingSourceLocation finds the nearest preceding tag for a compare or branch instruction.
func containingSourceLocation(tags []sourceTag, off uint32) *sourceLocationExport {
	next := 0
	for next < len(tags) && tags[next].off <= off {
		next++
	}
	if next == 0 {
		return nil
	}
	tag := tags[next-1]
	src := &sourceLocationExport{File: tag.file, Line: tag.line}
	if tag.off != off {
		tagged := false
		src.Tagged = &tagged
	}
	return src
}

// sameDispatchOperand compares register or memory identities without render-time annotations.
func sameDispatchOperand(a, b asm.Operand) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case asm.OKReg:
		return a.Reg == b.Reg
	case asm.OKMem:
		return a.Mem == b.Mem
	default:
		return false
	}
}

type chainCompare struct {
	index  int
	target uint32
	next   uint32
}

// exportCompareChains recognizes equality dispatch through taken or fallthrough case branches.
func exportCompareChains(sdb *typeinfo.SymbolDB, res *symresolve.Resolver, fn *typeinfo.Function, insts []asm.DecodedInst, tags []sourceTag) ([]switchExport, error) {
	indexByOff := make(map[uint32]int, len(insts))
	for i, inst := range insts {
		indexByOff[inst.Off] = i
	}
	compares := make(map[uint32]chainCompare)
	for i, inst := range insts {
		if inst.Op != asm.OpCMP || inst.Src.Kind != asm.OKImm || (inst.Dst.Kind != asm.OKReg && inst.Dst.Kind != asm.OKMem) || i+1 >= len(insts) {
			continue
		}
		branch := insts[i+1]
		if branch.Op != asm.OpJcc || branch.Target < 0 || inst.Off+uint32(inst.Len) != branch.Off {
			continue
		}
		step := chainCompare{index: i}
		switch strings.ToUpper(branch.Mnemonic) {
		case "JZ", "JE":
			step.target, step.next = uint32(branch.Target), branch.Off+uint32(branch.Len)
		case "JNZ", "JNE":
			step.target, step.next = branch.Off+uint32(branch.Len), uint32(branch.Target)
		default:
			continue
		}
		// A long equality branch is encoded as JNZ over a near JMP.
		if targetIdx, ok := indexByOff[step.target]; ok && insts[targetIdx].Op == asm.OpJMP && insts[targetIdx].Target >= 0 {
			step.target = uint32(insts[targetIdx].Target)
		}
		compares[inst.Off] = step
	}
	predecessors := make(map[uint32]bool)
	for _, step := range compares {
		if next, ok := compares[step.next]; ok && sameDispatchOperand(insts[step.index].Dst, insts[next.index].Dst) {
			predecessors[step.next] = true
		}
	}
	switches := make([]switchExport, 0)
	for _, firstInst := range insts {
		first, ok := compares[firstInst.Off]
		if !ok || predecessors[firstInst.Off] {
			continue
		}
		members := make([]chainCompare, 0)
		seen := make(map[uint32]bool)
		current := first
		var defaultOff uint32
		for {
			off := insts[current.index].Off
			if seen[off] {
				return nil, fmt.Errorf("%s compare chain cycle at %04x", fn.Name, off)
			}
			seen[off] = true
			members = append(members, current)
			next, ok := compares[current.next]
			if !ok || !sameDispatchOperand(firstInst.Dst, insts[next.index].Dst) {
				defaultOff = current.next
				break
			}
			current = next
		}
		if len(members) < 2 {
			continue
		}
		if _, ok := indexByOff[defaultOff]; !ok {
			return nil, fmt.Errorf("%s compare chain at %04x has undecoded default %04x", fn.Name, firstInst.Off, defaultOff)
		}
		defaultTarget, err := resolveSwitchDefault(insts, tags, defaultOff)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fn.Name, err)
		}
		expr, name := switchOperand(sdb, res, fn, insts, first.index, firstInst.Dst, 0)
		sw := switchExport{Addr: fmt.Sprintf("%04x", firstInst.Off), Kind: "chain", Operand: expr, OperandVar: name, Default: defaultTarget, Cases: make([]switchCaseExport, 0, len(members))}
		var firstSource *sourceLocationExport
		for _, member := range members {
			cmp := insts[member.index]
			src := containingSourceLocation(tags, cmp.Off)
			if src != nil {
				if firstSource == nil {
					firstSource = src
				} else if firstSource.File != src.File || firstSource.Line != src.Line {
					sw.MultiLine = true
				}
				if cmp.Off == firstInst.Off && src.Tagged == nil {
					sw.SrcLine = src
				}
			}
			sw.Cases = append(sw.Cases, switchCaseExport{Value: int(int16(cmp.Src.Imm)), Addr: fmt.Sprintf("%04x", member.target), Src: targetSourceLocation(insts, tags, member.target)})
		}
		switches = append(switches, sw)
	}
	return switches, nil
}
