package asm

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/sirgwain/stars-asm/dasm/nb09"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

// AssemblyFunction describes a code entry and its decode boundary, without a C signature.
// End is exclusive and may include padding or unnamed code after the function.
type AssemblyFunction struct {
	Name     string
	Addr     typeinfo.Addr
	End      uint32
	Origin   string
	Aliases  []string
	exactEnd uint32
}

// Program indexes executable code and public names independently of typed analysis.
type Program struct {
	Image     *ImageNE
	Functions []*AssemblyFunction
	symbols   map[typeinfo.Addr][]string
	entries   map[typeinfo.Addr]*AssemblyFunction
	ranges    []codeRange
}

// codeRange bounds one module's initialized code contribution.
type codeRange struct {
	Addr typeinfo.Addr
	End  uint32
}

// OpenProgram loads an NE executable for assembly-only inspection. NB09 is optional;
// malformed debug data is an error, while missing debug data leaves names unavailable.
func OpenProgram(path string, exportFiles ...string) (*Program, error) {
	img, err := OpenNE(path)
	if err != nil {
		return nil, err
	}
	if err := img.LoadExports(exportFiles...); err != nil {
		return nil, err
	}
	p := &Program{Image: img, symbols: make(map[typeinfo.Addr][]string), entries: make(map[typeinfo.Addr]*AssemblyFunction)}
	db, err := nb09.Load(path)
	if err == nil {
		if err := p.loadSymbols(db); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, nb09.ErrNB09NotFound) {
		return nil, err
	}
	if img.EntryPoint.Seg != 0 {
		if !p.codeAddress(img.EntryPoint) {
			return nil, fmt.Errorf("NE entry point %s is outside initialized code", img.EntryPoint)
		}
		p.addEntry(img.EntryPoint, "", "entry point")
	}
	if err := p.discoverCalls(); err != nil {
		return nil, err
	}
	return p, nil
}

// loadSymbols maps CodeView addresses through its segment map, retaining aliases
// and code/module boundaries but deliberately ignoring types and project overrides.
func (p *Program) loadSymbols(db *nb09.NB09DB) error {
	address := func(cv nb09.Addr16) (typeinfo.Addr, error) {
		if cv.Seg == 0 || int(cv.Seg) > len(db.SegMap.Segs) {
			return typeinfo.Addr{}, fmt.Errorf("invalid CodeView segment %04x", cv.Seg)
		}
		s := db.SegMap.Segs[cv.Seg-1]
		if s.Frame == 0 || int(s.Frame) > len(p.Image.Segs) {
			return typeinfo.Addr{}, fmt.Errorf("invalid NE frame %04x for CodeView segment %04x", s.Frame, cv.Seg)
		}
		return typeinfo.Addr{Seg: s.Frame, Off: s.Off + uint32(cv.Off)}, nil
	}
	for _, rec := range db.GlobalPub.Symbols.Records {
		s, ok := rec.Parsed.(*nb09.SPub16)
		if !ok || s.Addr.Seg == 0 || s.Addr.Seg == 0xffff {
			continue // Absolute symbols do not identify locations in the image.
		}
		a, err := address(s.Addr)
		if err != nil {
			return fmt.Errorf("public %s: %w", s.Name, err)
		}
		if !slices.Contains(p.symbols[a], s.Name) {
			p.symbols[a] = append(p.symbols[a], s.Name)
		}
		if p.codeAddress(a) {
			p.addEntry(a, s.Name, "public")
		}
	}
	for _, stream := range db.AlignSyms {
		for _, rec := range stream.Records {
			s, ok := rec.Parsed.(*nb09.SProc16)
			if !ok {
				continue
			}
			a, err := address(s.Addr)
			if err != nil {
				return fmt.Errorf("procedure %s: %w", s.Name, err)
			}
			if !p.codeAddress(a) || s.ProcLen == 0 || a.Off+uint32(s.ProcLen) > p.Image.Segs[a.Seg-1].MemSize {
				return fmt.Errorf("procedure %s has invalid code range at %s", s.Name, a)
			}
			f := p.addEntry(a, s.Name, "procedure")
			f.Name, f.Origin = s.Name, "procedure"
			f.exactEnd = min(a.Off+uint32(s.ProcLen), uint32(len(p.Image.Segs[a.Seg-1].Data)))
		}
	}
	for _, module := range db.Modules {
		for _, contribution := range module.SegInfo {
			if contribution.CB == 0 {
				continue
			}
			a, err := address(nb09.Addr16{Seg: contribution.Seg})
			if err != nil {
				return fmt.Errorf("module %s: %w", module.Name, err)
			}
			a.Off += contribution.Off
			if p.codeAddress(a) {
				end := a.Off + contribution.CB
				if end < a.Off || end > p.Image.Segs[a.Seg-1].MemSize {
					return fmt.Errorf("module %s has invalid code contribution at %s", module.Name, a)
				}
				end = min(end, uint32(len(p.Image.Segs[a.Seg-1].Data)))
				p.ranges = append(p.ranges, codeRange{Addr: a, End: end})
			}
		}
	}
	for _, names := range p.symbols {
		slices.Sort(names)
	}
	return nil
}

// codeAddress reports whether an address refers to file-backed executable code.
func (p *Program) codeAddress(a typeinfo.Addr) bool {
	return a.Seg > 0 && int(a.Seg) <= len(p.Image.Segs) && p.Image.Segs[a.Seg-1].Flags&1 == 0 && a.Off < uint32(len(p.Image.Segs[a.Seg-1].Data))
}

// addEntry registers a known code address and preserves all public aliases.
func (p *Program) addEntry(a typeinfo.Addr, name, origin string) *AssemblyFunction {
	f, exists := p.entries[a]
	if !exists {
		f = &AssemblyFunction{Addr: a, Name: fmt.Sprintf("sub_%04x_%04x", a.Seg, a.Off), Origin: origin}
		p.entries[a] = f
		p.Functions = append(p.Functions, f)
	}
	if name != "" && !slices.Contains(f.Aliases, name) {
		f.Aliases = append(f.Aliases, name)
		slices.Sort(f.Aliases)
		f.Name = strings.TrimPrefix(f.Aliases[0], "_")
	}
	return f
}

// boundFunctions bounds decode windows by initialized segments, module contributions
// and subsequent entries. Only procedure debug records provide exact lengths.
func (p *Program) boundFunctions() {
	slices.SortFunc(p.Functions, func(a, b *AssemblyFunction) int { return typeinfo.CompareAddr(a.Addr, b.Addr) })
	for i, f := range p.Functions {
		f.End = uint32(len(p.Image.Segs[f.Addr.Seg-1].Data))
		for _, r := range p.ranges {
			if r.Addr.Seg == f.Addr.Seg && r.Addr.Off <= f.Addr.Off && f.Addr.Off < r.End {
				f.End = min(f.End, r.End)
			}
		}
		if i+1 < len(p.Functions) && p.Functions[i+1].Addr.Seg == f.Addr.Seg {
			f.End = min(f.End, p.Functions[i+1].Addr.Off)
		}
		if f.exactEnd != 0 {
			f.End = min(f.End, f.exactEnd)
		}
	}
}

// discoverCalls adds unnamed code entries reached by direct near or relocated far
// calls. Indirect calls do not reveal a concrete target and are left unresolved.
func (p *Program) discoverCalls() error {
	visited := make(map[typeinfo.Addr]bool)
	for {
		p.boundFunctions()
		pending := slices.Clone(p.Functions)
		changed := false
		for _, f := range pending {
			if visited[f.Addr] {
				continue
			}
			visited[f.Addr] = true
			decoded, err := p.Disassemble(*f)
			if err != nil {
				return fmt.Errorf("decode %s at %s: %w", f.Name, f.Addr, err)
			}
			for _, inst := range decoded.Instrs {
				a, ok := directCallTarget(f.Addr.Seg, inst)
				if !ok || !p.codeAddress(a) {
					continue
				}
				if _, exists := p.entries[a]; !exists {
					p.addEntry(a, "", "call")
					changed = true
				}
			}
		}
		if !changed {
			return nil
		}
	}
}

// directCallTarget resolves direct near calls and NE internal far-call fixups.
func directCallTarget(seg uint16, inst DecodedInst) (typeinfo.Addr, bool) {
	if inst.Mnemonic == "CALL" && inst.Target >= 0 {
		return typeinfo.Addr{Seg: seg, Off: uint32(inst.Target)}, true
	}
	if inst.Op == OpCALLF && inst.Fixup != nil && inst.Fixup.Target == FixupTargetInternalRef {
		return typeinfo.Addr{Seg: inst.Fixup.ResolvedSeg, Off: uint32(inst.Fixup.ResolvedOff)}, true
	}
	return typeinfo.Addr{}, false
}

// FindFunction selects a code entry by its public alias, synthesized name, or
// case-insensitive C/Pascal name. Ambiguous aliases require address selection.
func (p *Program) FindFunction(name string) (*AssemblyFunction, error) {
	key := strings.ToLower(strings.TrimPrefix(name, "_"))
	var match *AssemblyFunction
	for _, f := range p.Functions {
		names := append(slices.Clone(f.Aliases), f.Name)
		for _, alias := range names {
			if strings.ToLower(strings.TrimPrefix(alias, "_")) == key {
				if match != nil && match != f {
					return nil, fmt.Errorf("function name %q is ambiguous; select --address", name)
				}
				match = f
				break
			}
		}
	}
	if match == nil {
		return nil, fmt.Errorf("code entry %q not found", name)
	}
	return match, nil
}

// FunctionAt selects an initialized code address, bounded by known entries and
// module contributions. A positive length overrides the inferred window.
func (p *Program) FunctionAt(a typeinfo.Addr, length uint32) (AssemblyFunction, error) {
	if !p.codeAddress(a) {
		return AssemblyFunction{}, fmt.Errorf("address %s is outside initialized code", a)
	}
	f := AssemblyFunction{Addr: a, Name: fmt.Sprintf("sub_%04x_%04x", a.Seg, a.Off), Origin: "address", End: uint32(len(p.Image.Segs[a.Seg-1].Data))}
	if entry, found := p.entries[a]; found {
		f = *entry
	} else {
		for _, entry := range p.Functions {
			if entry.Addr.Seg == a.Seg && entry.Addr.Off > a.Off {
				f.End = min(f.End, entry.Addr.Off)
			}
		}
		for _, r := range p.ranges {
			if r.Addr.Seg == a.Seg && r.Addr.Off <= a.Off && a.Off < r.End {
				f.End = min(f.End, r.End)
			}
		}
	}
	if length > 0 {
		if length > uint32(len(p.Image.Segs[a.Seg-1].Data))-a.Off {
			return AssemblyFunction{}, fmt.Errorf("length %d extends past initialized code at %s", length, a)
		}
		f.End = a.Off + length
	}
	return f, nil
}

// Disassemble decodes a bounded assembly entry without invoking typed analysis.
func (p *Program) Disassemble(f AssemblyFunction) (*DecodedFunc, error) {
	if !p.codeAddress(f.Addr) || f.End <= f.Addr.Off || f.End > uint32(len(p.Image.Segs[f.Addr.Seg-1].Data)) {
		return nil, fmt.Errorf("invalid decode window for %s at %s", f.Name, f.Addr)
	}
	// DecodeFunc needs only address, name and length; no C types are inferred.
	// A 65536-byte window uses Len=0, DecodeFunc's full-segment representation.
	fs := &typeinfo.Function{Name: f.Name, Addr: f.Addr, Len: uint16(f.End - f.Addr.Off)}
	return DecodeFunc(NewFuncContext(p.Image, fs))
}
