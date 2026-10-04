package stars

import (
	"testing"

	"github.com/sirgwain/stars-asm/dasm/stars/asm"
	"github.com/sirgwain/stars-asm/dasm/stars/symresolve"
	"github.com/sirgwain/stars-asm/dasm/testfixture"
)

// TestTableSwitchExports checks original table values, shared destinations, source tags, and jump-stub defaults.
func TestTableSwitchExports(t *testing.T) {
	fx := testfixture.Stars(t)
	resolver := symresolve.NewResolver(fx.Image, fx.SDB)
	count := 0
	for _, fn := range fx.SDB.Functions {
		if fn.IsOverride() {
			continue
		}
		decoded, err := asm.DecodeFunc(asm.NewFuncContext(fx.Image, fn))
		if err != nil {
			t.Fatal(err)
		}
		switches, err := exportSwitches(fx.SDB, resolver, fn, decoded, functionSourceTags(fx.SDB, fn))
		if err != nil {
			t.Fatal(err)
		}
		tables := switches[:0]
		for _, sw := range switches {
			if sw.Kind == "table" {
				tables = append(tables, sw)
			}
		}
		switches = tables
		count += len(switches)
		if fn.Name != "SatisfyOrders" {
			continue
		}
		if len(switches) != 2 {
			t.Fatalf("SatisfyOrders: %d tables", len(switches))
		}
		first, second := switches[0], switches[1]
		if first.Addr != "6ff2" || first.OperandVar != "action" || first.Bias != 1 {
			t.Fatalf("first dispatch: %+v", first)
		}
		firstLines := []uint16{245, 252, 230, 236, 213, 213, 248, 241, 241}
		secondLines := []uint16{333, 451, 333, 451, 333, 333, 308, 282, 267}
		for i, sw := range switches {
			want := firstLines
			if i == 1 {
				want = secondLines
			}
			if len(sw.Cases) != len(want) {
				t.Fatalf("table %d: %d entries", i, len(sw.Cases))
			}
			for j, c := range sw.Cases {
				if c.Value != j+1 || c.Src == nil || c.Src.File != "turn3.c" || c.Src.Line != want[j] {
					t.Fatalf("table %d case %d: %+v", i, j, c)
				}
			}
		}
		if second.Addr != "7b4e" || second.OperandVar != "action" || second.Bias != 1 || second.Default.Addr != "7b74" || second.Default.RawAddr != "701e" || second.Default.Src == nil || second.Default.Src.Line != 520 {
			t.Fatalf("second dispatch: %+v", second)
		}
	}
	if count != 55 {
		t.Fatalf("got %d tables, want 55", count)
	}
}

// TestCompareChainExports verifies message dispatch and multi-line if-chain evidence from initialized binary fixtures.
func TestCompareChainExports(t *testing.T) {
	fx := testfixture.Stars(t)
	resolver := symresolve.NewResolver(fx.Image, fx.SDB)
	for _, tc := range []struct {
		name      string
		operand   string
		addr      string
		file      string
		values    []int
		lines     []uint16
		multiLine bool
	}{
		{name: "RelationsDlg", operand: "message", addr: "048d", file: "battle.c", values: []int{2, 15, 20, 25, 272, 273}, lines: []uint16{147, 83, 73, 106, 62, 115}},
		{name: "ReportDlg", operand: "msg", addr: "0965", file: "report.c", values: []int{1, 2, 5, 15, 20, 36, 273, 276, 277, 513, 515, 516}, lines: []uint16{129, 394, 168, 383, 209, 204, 432, 323, 271, 222, 222, 222}},
		{name: "DrawScanFleetCount", operand: "iPlr", addr: "4856", multiLine: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fn := fx.SDB.GetFunction(tc.name)
			if fn == nil {
				t.Fatalf("missing function %s", tc.name)
			}
			decoded, err := asm.DecodeFunc(asm.NewFuncContext(fx.Image, fn))
			if err != nil {
				t.Fatal(err)
			}
			switches, err := exportSwitches(fx.SDB, resolver, fn, decoded, functionSourceTags(fx.SDB, fn))
			if err != nil {
				t.Fatal(err)
			}
			var found *switchExport
			for i := range switches {
				if switches[i].Addr == tc.addr && switches[i].Kind == "chain" {
					found = &switches[i]
					break
				}
			}
			if found == nil {
				t.Fatalf("missing chain %s", tc.addr)
			}
			if found.OperandVar != tc.operand || found.MultiLine != tc.multiLine {
				t.Fatalf("wrong dispatch evidence: %+v", found)
			}
			if tc.values == nil {
				return
			}
			if len(found.Cases) != len(tc.values) {
				t.Fatalf("%d cases, want %d", len(found.Cases), len(tc.values))
			}
			for i, c := range found.Cases {
				if c.Value != tc.values[i] || c.Src == nil || c.Src.File != tc.file || c.Src.Line != tc.lines[i] {
					t.Fatalf("case %d: %+v", i, c)
				}
			}
		})
	}
}
