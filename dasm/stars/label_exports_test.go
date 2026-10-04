package stars

import (
	"testing"

	"github.com/sirgwain/stars-asm/dasm/stars/asm"
	"github.com/sirgwain/stars-asm/dasm/stars/symresolve"
	"github.com/sirgwain/stars-asm/dasm/testfixture"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

// TestLabelExports verifies named goto evidence, table entries, and unreferenced debug labels.
func TestLabelExports(t *testing.T) {
	fx := testfixture.Stars(t)
	resolver := symresolve.NewResolver(fx.Image, fx.SDB)
	for _, tc := range []struct {
		function, name, file string
		targetLine, fromLine uint16
		backward             bool
	}{
		{"UpdateResearchStatus", "RedoItAll", "turn2.c", 2712, 2902, true},
		{"UpdateResearchStatus", "CheckForBreakthrough", "turn2.c", 2756, 2856, true},
		{"DrawVCReport", "LOrIt", "report.c", 854, 863, true},
		{"DrawResearchDlg", "PrintYear", "research.c", 491, 475, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fn := fx.SDB.GetFunction(tc.function)
			if fn == nil {
				t.Fatalf("missing function %s", tc.function)
			}
			decoded, err := asm.DecodeFunc(asm.NewFuncContext(fx.Image, fn))
			if err != nil {
				t.Fatal(err)
			}
			tags := functionSourceTags(fx.SDB, fn)
			switches, err := exportSwitches(fx.SDB, resolver, fn, decoded, tags)
			if err != nil {
				t.Fatal(err)
			}
			labels, err := exportLabels(fn, decoded, tags, switches)
			if err != nil {
				t.Fatal(err)
			}
			var found *labelExport
			for i := range labels {
				if labels[i].Name == tc.name {
					found = &labels[i]
					break
				}
			}
			if found == nil || !found.Debug || found.Src == nil || found.Src.File != tc.file || found.Src.Line != tc.targetLine {
				t.Fatalf("unexpected label: %+v", found)
			}
			matched := false
			for _, ref := range found.Refs {
				if ref.Src != nil && ref.Src.Line == tc.fromLine && ref.Src.File == tc.file && ref.Backward == tc.backward {
					matched = true
				}
			}
			if !matched {
				t.Fatalf("missing reference from line %d: %+v", tc.fromLine, found.Refs)
			}
		})
	}
	fn := fx.SDB.GetFunction("SatisfyOrders")
	if fn == nil {
		t.Fatal("missing SatisfyOrders")
	}
	decoded, err := asm.DecodeFunc(asm.NewFuncContext(fx.Image, fn))
	if err != nil {
		t.Fatal(err)
	}
	tags := functionSourceTags(fx.SDB, fn)
	switches, err := exportSwitches(fx.SDB, resolver, fn, decoded, tags)
	if err != nil {
		t.Fatal(err)
	}
	// Add a realistic debug symbol at the initialized procedure entry to exercise
	// preservation of symbols with no incoming branches in the decoded binary.
	fixture := *fn
	fixture.Labels = append(append([]typeinfo.Label(nil), fn.Labels...), typeinfo.Label{Name: "ProcedureEntry", Addr: fn.Addr})
	labels, err := exportLabels(&fixture, decoded, tags, switches)
	if err != nil {
		t.Fatal(err)
	}
	entryFound, sharedFound := false, false
	for _, label := range labels {
		if label.Name == "ProcedureEntry" {
			entryFound = label.Debug && len(label.Refs) == 0 && label.Refs != nil
		}
		if label.Addr != "7232" {
			continue
		}
		values := make([]int, 0)
		for _, ref := range label.Refs {
			if ref.Kind == "table" && ref.Switch == "7b4e" {
				if ref.From != "7b5d" || !ref.Backward || ref.Value == nil || ref.Src == nil || ref.Src.Line != 519 {
					t.Fatalf("bad table reference: %+v", ref)
				}
				values = append(values, *ref.Value)
			}
		}
		want := []int{1, 3, 5, 6}
		if len(values) != len(want) {
			t.Fatalf("shared table values: %v", values)
		}
		for i := range want {
			if values[i] != want[i] {
				t.Fatalf("shared table values: %v", values)
			}
		}
		sharedFound = true
	}
	if !entryFound || !sharedFound {
		t.Fatalf("missing entry or shared table target: %v, %v", entryFound, sharedFound)
	}
}
