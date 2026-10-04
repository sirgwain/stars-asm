package stars

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sirgwain/stars-asm/dasm/stars/asm"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

type sourceTag struct {
	off  uint32
	file string
	line uint16
}

type functionLinesExport struct {
	File           string `json:"file,omitempty"`
	Addr           string `json:"addr"`
	Segment        uint16 `json:"segment"`
	FirstLine      int    `json:"firstLine,omitempty"`
	LastLine       int    `json:"lastLine,omitempty"`
	Len            uint16 `json:"len"`
	DecompiledFile string `json:"decompiledFile,omitempty"`
}

type instructionLineExport struct {
	Addr   string  `json:"addr"`
	File   string  `json:"file,omitempty"`
	Line   *uint16 `json:"line"`
	Tagged bool    `json:"tagged"`
}

type instructionLinesExport struct {
	Insts []instructionLineExport `json:"insts"`
}

// functionSourceTags collects NB09 line records within a procedure's address range.
func functionSourceTags(sdb *typeinfo.SymbolDB, fn *typeinfo.Function) []sourceTag {
	tags := make([]sourceTag, 0)
	for _, source := range sdb.Sources {
		if source.Addr.Seg != fn.Addr.Seg {
			continue
		}
		for _, line := range source.Lines {
			if line.Off < fn.Addr.Off || line.Off >= fn.Addr.Off+uint32(fn.Len) {
				continue
			}
			tags = append(tags, sourceTag{line.Off, strings.ToLower(source.Source) + ".c", line.Line})
		}
	}
	slices.SortFunc(tags, func(a, b sourceTag) int {
		if c := cmp.Compare(a.off, b.off); c != 0 {
			return c
		}
		if c := strings.Compare(a.file, b.file); c != 0 {
			return c
		}
		return cmp.Compare(a.line, b.line)
	})
	return slices.Compact(tags)
}

// exportFunctionLines describes source coverage and distinguishes inherited instruction lines.
func exportFunctionLines(fn *typeinfo.Function, decoded *asm.DecodedFunc, tags []sourceTag) (functionLinesExport, instructionLinesExport) {
	summary := functionLinesExport{Addr: fmt.Sprintf("%04x", fn.Addr.Off), Segment: fn.Addr.Seg, Len: fn.Len}
	for _, tag := range tags {
		if summary.File == "" {
			summary.File = tag.file
		}
		if summary.FirstLine == 0 || int(tag.line) < summary.FirstLine {
			summary.FirstLine = int(tag.line)
		}
		summary.LastLine = max(summary.LastLine, int(tag.line))
	}
	if summary.File != "" && summary.File != strings.ToLower(fn.Module)+".c" {
		summary.DecompiledFile = fn.Module + ".c"
	}
	insts := slices.Clone(decoded.Instrs)
	slices.SortFunc(insts, func(a, b asm.DecodedInst) int { return cmp.Compare(a.Off, b.Off) })
	lines := instructionLinesExport{Insts: make([]instructionLineExport, 0, len(insts))}
	next := 0
	for _, inst := range insts {
		row := instructionLineExport{Addr: fmt.Sprintf("%04x", inst.Off)}
		for next < len(tags) && tags[next].off <= inst.Off {
			next++
		}
		if next > 0 {
			tag := tags[next-1]
			row.File, row.Line, row.Tagged = tag.file, &tag.line, tag.off == inst.Off
		}
		lines.Insts = append(lines.Insts, row)
	}
	return summary, lines
}

// writeSourceJSON writes deterministic, indented reconstruction evidence.
func writeSourceJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	if err := os.WriteFile(filepath.Clean(path), append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
