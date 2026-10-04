package asm

import (
	"fmt"
	"io"
	"strings"

	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

// AssemblyOptions controls the untyped assembly listing and offset filter.
type AssemblyOptions struct {
	ShowBytes, ShowOffsets, RawOperands bool
	From, To                            uint32
}

// WriteAssembly renders reachable instructions, public/global names and direct
// call targets without entering the machine, semantic or decompilation pipeline.
func (p *Program) WriteAssembly(w io.Writer, f AssemblyFunction, opt AssemblyOptions) error {
	decoded, err := p.Disassemble(f)
	if err != nil {
		return err
	}
	var out strings.Builder
	fmt.Fprintf(&out, "; %s at %s\n; decode window: %d bytes (%s); no C signature inferred\n", f.Name, f.Addr, f.End-f.Addr.Off, f.Origin)
	labels := make(map[uint32]bool)
	for _, inst := range decoded.Instrs {
		if inst.Off+uint32(inst.Len) > f.End {
			return fmt.Errorf("instruction at %04x:%04x crosses decode boundary %04x; supply --length", f.Addr.Seg, inst.Off, f.End)
		}
		if (inst.Op == OpJMP || inst.Op == OpJcc || inst.Op == OpDW) && inst.Target >= 0 {
			labels[uint32(inst.Target)] = true
		}
	}
	for _, inst := range decoded.Instrs {
		if opt.From != 0 && inst.Off < opt.From || opt.To != 0 && inst.Off >= opt.To {
			continue
		}
		if labels[inst.Off] {
			fmt.Fprintf(&out, "\nL_%04x:\n", inst.Off)
		}
		if opt.ShowOffsets {
			fmt.Fprintf(&out, "%04x:%04x  ", f.Addr.Seg, inst.Off)
		}
		if opt.ShowBytes {
			fmt.Fprintf(&out, "%-23x ", inst.Bytes)
		}
		text := strings.TrimSpace(inst.StringRaw())
		// These operands describe implicit machine effects, not assembler syntax.
		switch inst.Mnemonic {
		case "CBW", "CWD", "MOVSB", "MOVSW", "STOSB", "STOSW", "LODSB", "LODSW", "SCASB", "SCASW":
			text = inst.Mnemonic
		case "INC", "DEC":
			text = fmt.Sprintf("%-9s %s", inst.Mnemonic, inst.Dst.String())
		case "DB":
			text = fmt.Sprintf("DB        0x%02x ; unsupported opcode", inst.Bytes[0])
		}
		for _, operand := range []Operand{inst.Dst, inst.Src} {
			if operand.Kind == OKMem && inst.Op != OpLES && inst.Op != OpLDS && inst.Op != OpLEA {
				width := map[int]string{1: "byte", 2: "word", 4: "dword", 8: "qword", 10: "tbyte"}[operand.Width()]
				if inst.Mnemonic == "CALLF" || inst.Mnemonic == "JMPF" {
					width = "dword"
				}
				text = strings.Replace(text, operand.String(), width+" ptr "+operand.String(), 1)
			}
		}
		if inst.Src.Kind == OKReg && inst.Src.Reg == RegCX {
			switch inst.Mnemonic {
			case "SHL", "SHR", "SAR", "ROL", "ROR", "RCL", "RCR":
				text = strings.Replace(text, ", cx", ", cl", 1)
			}
		}
		if !opt.RawOperands {
			if target, ok := directCallTarget(f.Addr.Seg, inst); ok {
				name := target.String()
				if entry, found := p.entries[target]; found {
					name = entry.Name
				} else if names := p.symbols[target]; len(names) > 0 {
					name = strings.Join(names, "/")
				}
				text = fmt.Sprintf("%-9s %s ; %s", inst.Mnemonic, name, target)
			} else if inst.Op == OpCALLF && inst.Fixup != nil && inst.Fixup.Target == FixupTargetImportOrdinal {
				text = fmt.Sprintf("CALLF     %s", inst.Fixup.String())
			} else if (inst.Op == OpJMP || inst.Op == OpJcc || inst.Op == OpDW) && inst.Target >= 0 {
				text = fmt.Sprintf("%-9s L_%04x", inst.Mnemonic, inst.Target)
			}
			for _, operand := range []Operand{inst.Dst, inst.Src} {
				if operand.Kind != OKMem || !operand.Mem.Direct || (operand.Mem.SegOverride != RegNone && operand.Mem.SegOverride != RegDS) {
					continue
				}
				a := typeinfo.Addr{Seg: p.Image.DataSegment, Off: uint32(uint16(operand.Mem.Disp))}
				if names := p.symbols[a]; len(names) > 0 {
					text += " ; " + strings.Join(names, "/")
				}
			}
		}
		if inst.HasREP() {
			text = "REP " + text
		} else if inst.HasREPNE() {
			text = "REPNE " + text
		}
		if inst.hasLOCK {
			text = "LOCK " + text
		}
		fmt.Fprintln(&out, text)
	}
	_, err = io.WriteString(w, out.String())
	return err
}
