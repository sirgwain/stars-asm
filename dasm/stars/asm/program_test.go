package asm

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sirgwain/stars-asm/dasm/nb09"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
)

// assemblyFixture writes a complete NE image containing a far-returning main,
// an unnamed near-call helper, a relocated far call, and initialized data.
func assemblyFixture(t *testing.T) string {
	t.Helper()
	b := make([]byte, 0x204)
	copy(b, "MZ")
	binary.LittleEndian.PutUint32(b[0x3c:], 0x40)
	ne := b[0x40:]
	copy(ne, "NE")
	binary.LittleEndian.PutUint16(ne[0x0e:], 2)
	binary.LittleEndian.PutUint16(ne[0x16:], 1)
	binary.LittleEndian.PutUint16(ne[0x1c:], 2)
	binary.LittleEndian.PutUint16(ne[0x22:], 0x40)
	binary.LittleEndian.PutUint16(ne[0x24:], 0x50)
	binary.LittleEndian.PutUint16(ne[0x26:], 0x54)
	binary.LittleEndian.PutUint16(ne[0x32:], 4)
	for i, words := range [][4]uint16{{0x10, 0x40, 0x100, 0x40}, {0x20, 4, 1, 4}} {
		for j, word := range words {
			binary.LittleEndian.PutUint16(b[0x80+i*8+j*2:], word)
		}
	}
	copy(b[0x100:], []byte{0x55, 0x8b, 0xec, 0x0e, 0xe8, 0x19, 0, 0x26, 0x8b, 0x01, 0xa1, 0, 0, 0xcb})
	copy(b[0x120:], []byte{0x55, 0x8b, 0xec, 0x9a, 0x30, 0, 0xff, 0xff, 0xcb})
	b[0x130] = 0xcb
	binary.LittleEndian.PutUint16(b[0x140:], 1)
	copy(b[0x142:], []byte{2, 0, 0x26, 0, 1, 0, 0, 0})
	binary.LittleEndian.PutUint16(b[0x200:], 5)
	path := filepath.Join(t.TempDir(), "fixture.exe")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestProgramPublicSymbolsAndCalls exercises rc4-style public-only names,
// CodeView frame mapping, aliases, bounded private code and assembly rendering.
func TestProgramPublicSymbolsAndCalls(t *testing.T) {
	img, err := OpenNE(assemblyFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := img.LoadExports(); err != nil {
		t.Fatal(err)
	}
	p := &Program{Image: img, symbols: make(map[typeinfo.Addr][]string), entries: make(map[typeinfo.Addr]*AssemblyFunction)}
	db := &nb09.NB09DB{
		SegMap: nb09.SstSegMap{Segs: []nb09.SegMapDesc{{Frame: 2}, {Frame: 1}}},
		Modules: map[uint16]nb09.SstModule{1: {Name: "fixture.obj", SegInfo: []nb09.ModuleSegInfo{
			{Seg: 2, Off: 0, CB: 0x20}, {Seg: 2, Off: 0x20, CB: 0x10}, {Seg: 2, Off: 0x30, CB: 0x10},
		}}},
		GlobalPub: nb09.HashSymSubsection{Symbols: nb09.SymStream{Records: []nb09.SymRecord{
			{Parsed: &nb09.SPub16{Name: "_Main", Addr: nb09.Addr16{Seg: 2}}},
			{Parsed: &nb09.SPub16{Name: "MAIN_ALIAS", Addr: nb09.Addr16{Seg: 2}}},
			{Parsed: &nb09.SPub16{Name: "KNOWN", Addr: nb09.Addr16{Seg: 2, Off: 0x30}}},
			{Parsed: &nb09.SPub16{Name: "_cFleet", Addr: nb09.Addr16{Seg: 1}}},
			{Parsed: &nb09.SPub16{Name: "absolute", Addr: nb09.Addr16{Seg: 0xffff}}},
		}}},
	}
	if err := p.loadSymbols(db); err != nil {
		t.Fatal(err)
	}
	if err := p.discoverCalls(); err != nil {
		t.Fatal(err)
	}
	if len(p.Functions) != 3 {
		t.Fatalf("got %d code entries, want 3 (data and absolute publics excluded)", len(p.Functions))
	}
	main, err := p.FindFunction("main")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := p.FindFunction("main_alias")
	if err != nil || alias != main || main.Addr.Seg != 1 || main.End != 0x20 {
		t.Fatalf("alias or bounds mismatch: main=%+v alias=%+v error=%v", main, alias, err)
	}
	helper, err := p.FindFunction("sub_0001_0020")
	if err != nil || helper.Origin != "call" || helper.End != 0x30 {
		t.Fatalf("private helper=%+v error=%v", helper, err)
	}
	var listing strings.Builder
	if err := p.WriteAssembly(&listing, *main, AssemblyOptions{ShowBytes: true, ShowOffsets: true}); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"PUSH      cs", "CALL      sub_0001_0020", "es:[bx+di]", "; _cFleet", "0001:000d"} {
		if !strings.Contains(listing.String(), text) {
			t.Fatalf("listing lacks %q:\n%s", text, listing.String())
		}
	}
	listing.Reset()
	if err := p.WriteAssembly(&listing, *helper, AssemblyOptions{}); err != nil || !strings.Contains(listing.String(), "CALLF     KNOWN ; 0001:0030") {
		t.Fatalf("relocated helper listing: error=%v\n%s", err, listing.String())
	}
	if _, err := p.FunctionAt(typeinfo.Addr{Seg: 2}, 1); err == nil {
		t.Fatal("data segment accepted as code")
	}
	if _, err := p.FunctionAt(main.Addr, 0x41); err == nil {
		t.Fatal("decode window beyond initialized code accepted")
	}
}

// TestOpenProgramWithoutDebug verifies discovery from NE CS:IP and direct calls
// without any debug database or project-specific type files.
func TestOpenProgramWithoutDebug(t *testing.T) {
	p, err := OpenProgram(assemblyFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Functions) != 3 {
		t.Fatalf("got %d entries, want main and both callees", len(p.Functions))
	}
	main, err := p.FindFunction("sub_0001_0000")
	if err != nil || main.Origin != "entry point" || main.End != 0x20 {
		t.Fatalf("entry point=%+v error=%v", main, err)
	}
	decoded, err := p.Disassemble(*main)
	if err != nil || decoded.Instrs[len(decoded.Instrs)-1].Op != OpRETF {
		t.Fatalf("entry point disassembly failed: %v", err)
	}
}

// TestOpenProgramRejectsMalformedDebug distinguishes absent metadata from a
// truncated NB09 directory, which must not silently become symbol-free input.
func TestOpenProgramRejectsMalformedDebug(t *testing.T) {
	path := assemblyFixture(t)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	debug := make([]byte, 24)
	copy(debug, "NB09")
	binary.LittleEndian.PutUint32(debug[4:], 8)
	binary.LittleEndian.PutUint16(debug[8:], 16)
	binary.LittleEndian.PutUint16(debug[10:], 12)
	binary.LittleEndian.PutUint32(debug[12:], 1)
	if err := os.WriteFile(path, append(b, debug...), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenProgram(path); !errors.Is(err, nb09.ErrNB09Malformed) {
		t.Fatalf("got error %v, want malformed debug data", err)
	}
}
