package stars

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/sirgwain/stars-asm/dasm/stars/asm"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

type labelReferenceExport struct {
	Via      string                `json:"via,omitempty"`
	From     string                `json:"from"`
	Kind     string                `json:"kind"`
	Src      *sourceLocationExport `json:"src,omitempty"`
	Backward bool                  `json:"backward"`
	Switch   string                `json:"switch,omitempty"`
	Value    *int                  `json:"value,omitempty"`
}

type labelExport struct {
	off   uint32
	Name  string                 `json:"name"`
	Debug bool                   `json:"debug"`
	Addr  string                 `json:"addr"`
	Src   *sourceLocationExport  `json:"src,omitempty"`
	Refs  []labelReferenceExport `json:"refs"`
}

// exportLabels collects original debug labels and all direct and table branch references.
func exportLabels(fn *typeinfo.Function, decoded *asm.DecodedFunc, tags []sourceTag, switches []switchExport) ([]labelExport, error) {
	refs := make(map[uint32][]labelReferenceExport)
	debugOffsets := make(map[uint32]bool)
	for _, label := range fn.Labels {
		debugOffsets[label.Addr.Off] = true
	}
	indexByOff := make(map[uint32]int, len(decoded.Instrs))
	for i, inst := range decoded.Instrs {
		indexByOff[inst.Off] = i
	}
	for _, inst := range decoded.Instrs {
		if (inst.Op != asm.OpJMP && inst.Op != asm.OpJcc) || inst.Target < 0 {
			continue
		}
		off := uint32(inst.Target)
		refs[off] = append(refs[off], labelReferenceExport{From: fmt.Sprintf("%04x", inst.Off), Kind: strings.ToLower(inst.Mnemonic), Src: containingSourceLocation(tags, inst.Off), Backward: off < inst.Off})
		raw := off
		seen := make(map[uint32]bool)
		for !debugOffsets[off] && !seen[off] {
			seen[off] = true
			i, ok := indexByOff[off]
			if !ok || decoded.Instrs[i].Op != asm.OpJMP || decoded.Instrs[i].Target < 0 {
				break
			}
			off = uint32(decoded.Instrs[i].Target)
		}
		if off != raw && debugOffsets[off] {
			refs[off] = append(refs[off], labelReferenceExport{From: fmt.Sprintf("%04x", inst.Off), Kind: strings.ToLower(inst.Mnemonic), Src: containingSourceLocation(tags, inst.Off), Backward: off < inst.Off, Via: fmt.Sprintf("%04x", raw)})
		}
	}
	for _, sw := range switches {
		if sw.Kind != "table" {
			continue
		}
		i, found := slices.BinarySearchFunc(decoded.Instrs, sw.dispatchOff, func(inst asm.DecodedInst, off uint32) int { return cmp.Compare(inst.Off, off) })
		if !found {
			return nil, fmt.Errorf("%s table dispatch %04x is not decoded", fn.Name, sw.dispatchOff)
		}
		for j := i + 1; j < len(decoded.Instrs) && decoded.Instrs[j].Op == asm.OpDW; j++ {
			entry := decoded.Instrs[j]
			if entry.Target < 0 {
				return nil, fmt.Errorf("%s table word %04x has no target", fn.Name, entry.Off)
			}
			value := sw.Bias + j - i - 1
			off := uint32(entry.Target)
			refs[off] = append(refs[off], labelReferenceExport{From: fmt.Sprintf("%04x", sw.dispatchOff), Kind: "table", Src: containingSourceLocation(tags, sw.dispatchOff), Backward: off < sw.dispatchOff, Switch: sw.Addr, Value: &value})
		}
	}
	labels := make([]labelExport, 0, len(refs)+len(fn.Labels))
	for _, label := range fn.Labels {
		if label.Name == "" {
			return nil, fmt.Errorf("%s debug label at %04x has no name", fn.Name, label.Addr.Off)
		}
		off := label.Addr.Off
		debugOffsets[off] = true
		labels = append(labels, labelExport{off: off, Name: label.Name, Debug: true, Addr: fmt.Sprintf("%04x", off), Src: targetSourceLocation(decoded.Instrs, tags, off), Refs: make([]labelReferenceExport, 0)})
	}
	for off := range refs {
		if debugOffsets[off] {
			continue
		}
		labels = append(labels, labelExport{off: off, Name: fmt.Sprintf("L_%04x", off), Addr: fmt.Sprintf("%04x", off), Src: targetSourceLocation(decoded.Instrs, tags, off), Refs: make([]labelReferenceExport, 0)})
	}
	slices.SortFunc(labels, func(a, b labelExport) int {
		if c := strings.Compare(a.Addr, b.Addr); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	for i := range labels {
		list, ok := refs[labels[i].off]
		if !ok {
			continue
		}
		slices.SortStableFunc(list, func(a, b labelReferenceExport) int {
			if c := strings.Compare(a.From, b.From); c != 0 {
				return c
			}
			if c := strings.Compare(a.Kind, b.Kind); c != 0 {
				return c
			}
			if a.Value != nil && b.Value != nil {
				return cmp.Compare(*a.Value, *b.Value)
			}
			return 0
		})
		labels[i].Refs = list
	}
	return labels, nil
}
