package stars

import (
	"testing"

	"github.com/sirgwain/stars-asm/dasm/stars/asm"
	"github.com/sirgwain/stars-asm/dasm/testfixture"
)

// TestSourceExports verifies source coverage and instruction inheritance against the original binary.
func TestSourceExports(t *testing.T) {
	fx := testfixture.Stars(t)
	fn := fx.SDB.GetFunction("DrawResearchDlg")
	if fn == nil {
		t.Fatal("DrawResearchDlg missing")
	}
	decoded, err := asm.DecodeFunc(asm.NewFuncContext(fx.Image, fn))
	if err != nil {
		t.Fatal(err)
	}
	tags := functionSourceTags(fx.SDB, fn)
	summary, lines := exportFunctionLines(fn, decoded, tags)
	if summary.File != "research.c" || summary.FirstLine > 324 || summary.LastLine < 608 {
		t.Fatalf("unexpected coverage: %+v", summary)
	}
	if len(lines.Insts) != len(decoded.Instrs) {
		t.Fatal("instruction coverage differs")
	}
	exact, inherited := 0, 0
	next := 0
	for i, row := range lines.Insts {
		off := decoded.Instrs[i].Off
		for next < len(tags) && tags[next].off <= off {
			next++
		}
		if next == 0 {
			if row.Line != nil || row.Tagged {
				t.Fatalf("instruction before first tag has source: %+v", row)
			}
			continue
		}
		tag := tags[next-1]
		if row.Line == nil || *row.Line != tag.line || row.File != tag.file || row.Tagged != (tag.off == off) {
			t.Fatalf("wrong source for %04x: %+v", off, row)
		}
		if row.Tagged {
			exact++
		} else {
			inherited++
		}
	}
	if exact == 0 || inherited == 0 {
		t.Fatalf("missing exact or inherited lines: %d, %d", exact, inherited)
	}
}
