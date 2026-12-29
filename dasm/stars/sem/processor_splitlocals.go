package sem

import (
	"fmt"

	"github.com/sirgwain/stars-asm/dasm/stars/machine"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

// splitLocalsProcessor renames block-scoped locals that cannot share a
// function-level declaration with a local of the same name.
type splitLocalsProcessor struct {
	fs *typeinfo.Function
}

// scopedLocal identifies one declaration of a local name.
type scopedLocal struct {
	name     string
	bpOffset int
	scopeID  int
}

// localWriters maps a local name to the declarations that may have made the
// last write to it, and to those that hold a value of their own.
type localWriters struct {
	last, written map[scopedLocal]bool
}

// ProcessFunc finds reads of a scalar local that may follow a write to
// another local of the same name in a different stack slot. Lowering declares
// one variable per name, so that write would replace the value the original
// kept in the other slot. The more deeply scoped local of each such pair is
// renamed after the start of its block. Aggregates keep sharing: they are
// filled a field at a time, so a read here does not show that the original
// had set what it reads.
func (p *splitLocalsProcessor) ProcessFunc(_ *Result, f *Func) bool {
	shared := p.sharedScalars()
	if len(shared) == 0 || len(f.Blocks) == 0 {
		return false
	}

	in := map[machine.BlockID]localWriters{f.Blocks[0].ID: newLocalWriters()}
	for changed := true; changed; {
		changed = false
		for _, block := range f.Blocks {
			state, ok := in[block.ID]
			if !ok {
				continue
			}
			state = state.clone()
			for _, effect := range block.Effects {
				state.transfer(effect, shared, nil)
			}
			for _, succ := range f.CFG.Successors(block.ID) {
				if _, ok := in[succ]; !ok {
					in[succ] = newLocalWriters()
					changed = true
				}
				changed = in[succ].merge(state) || changed
			}
		}
	}

	renames := map[scopedLocal]string{}
	for _, block := range f.Blocks {
		state, ok := in[block.ID]
		if !ok {
			continue
		}
		state = state.clone()
		for _, effect := range block.Effects {
			state.transfer(effect, shared, func(read, writer scopedLocal) {
				inner := read
				if writer.scopeID > read.scopeID {
					inner = writer
				}
				renames[inner] = fmt.Sprintf("%s_%04x", inner.name, p.fs.Scopes[inner.scopeID].Addr.Off)
			})
		}
	}
	if len(renames) == 0 {
		return false
	}

	for _, v := range p.fs.Vars {
		if name, ok := renames[scopedLocalOf(v)]; ok {
			v.Name = name
			f.RecoveredLocals = append(f.RecoveredLocals, &v)
		}
	}
	w := semRewriter{
		lvalue: func(_ *semRewriter, value LValue) (LValue, bool, bool) {
			local, ok := value.(*Local)
			if !ok {
				return nil, false, false
			}
			name, ok := renames[scopedLocalOf(local.FunctionVar)]
			if !ok {
				return value, false, true
			}
			next := *local
			next.Name = name
			return &next, true, true
		},
	}
	for i := range f.Blocks {
		f.Blocks[i].Effects, _ = w.rewriteEffects(f.Blocks[i].Effects)
	}
	return true
}

// sharedScalars returns the names of scalar locals declared in more than one
// stack slot.
func (p *splitLocalsProcessor) sharedScalars() map[string]bool {
	slots := map[string]int{}
	shared := map[string]bool{}
	for _, v := range p.fs.Vars {
		switch v.Type.(type) {
		case *typeinfo.Primitive, *typeinfo.Pointer, *typeinfo.Enum:
		default:
			continue
		}
		if slot, ok := slots[v.Name]; ok && slot != v.BPOffset {
			shared[v.Name] = true
		} else {
			slots[v.Name] = v.BPOffset
		}
	}
	return shared
}

// scopedLocalOf returns the declaration a local variable refers to.
func scopedLocalOf(v typeinfo.FunctionVar) scopedLocal {
	return scopedLocal{name: v.Name, bpOffset: v.BPOffset, scopeID: v.ScopeID}
}

// newLocalWriters returns the state at function entry, before any write.
func newLocalWriters() localWriters {
	return localWriters{last: map[scopedLocal]bool{}, written: map[scopedLocal]bool{}}
}

// clone copies the state.
func (s localWriters) clone() localWriters {
	out := newLocalWriters()
	out.merge(s)
	return out
}

// merge unions other into s and reports growth.
func (s localWriters) merge(other localWriters) bool {
	before := len(s.last) + len(s.written)
	for v := range other.last {
		s.last[v] = true
	}
	for v := range other.written {
		s.written[v] = true
	}
	return len(s.last)+len(s.written) != before
}

// transfer applies one effect to the state. It calls conflict, when not nil,
// for each read of a local whose value a write to another slot may replace.
// A local whose address is taken is read and then written there.
func (s localWriters) transfer(effect Effect, shared map[string]bool, conflict func(read, writer scopedLocal)) {
	var dst *Local
	switch e := effect.(type) {
	case *Assign:
		dst, _ = e.Dst.(*Local)
	case *CallEffect:
		dst, _ = e.Result.(*Local)
	}
	var writes []scopedLocal
	walkEffect(effect, func(expr Expr) {
		if addr, ok := expr.(*AddressOf); ok {
			if target, ok := addr.Target.(*Local); ok && shared[target.Name] {
				writes = append(writes, scopedLocalOf(target.FunctionVar))
			}
		}
		local, ok := expr.(*Local)
		if !ok || local == dst || !shared[local.Name] {
			return
		}
		read := scopedLocalOf(local.FunctionVar)
		if conflict == nil || !s.written[read] {
			return
		}
		for writer := range s.last {
			if writer.name == read.name && writer.bpOffset != read.bpOffset {
				conflict(read, writer)
			}
		}
	})
	if dst != nil && shared[dst.Name] {
		writes = append(writes, scopedLocalOf(dst.FunctionVar))
	}
	for _, v := range writes {
		for writer := range s.last {
			if writer.name == v.name {
				delete(s.last, writer)
			}
		}
		s.last[v] = true
		s.written[v] = true
	}
}
