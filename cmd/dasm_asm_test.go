package cmd

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// assemblyOnlyFixture removes detailed symbol/type directory entries from the
// real executable while preserving its public names, segment map and code.
func assemblyOnlyFixture(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "dasm", "input", "stars.exe"))
	if err != nil {
		t.Fatal(err)
	}
	base := bytes.Index(b, []byte("NB09"))
	if base < 0 {
		t.Fatal("fixture has no NB09 metadata")
	}
	directory := base + int(binary.LittleEndian.Uint32(b[base+4:]))
	headerSize := int(binary.LittleEndian.Uint16(b[directory:]))
	entrySize := int(binary.LittleEndian.Uint16(b[directory+2:]))
	count := int(binary.LittleEndian.Uint32(b[directory+4:]))
	for i := 0; i < count; i++ {
		entry := b[directory+headerSize+i*entrySize:]
		switch binary.LittleEndian.Uint16(entry) {
		case 0x125, 0x12b: // sstAlignSym and sstGlobalTypes
			binary.LittleEndian.PutUint16(entry, 0)
		}
	}
	path := filepath.Join(t.TempDir(), "stars.exe")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestDasmAssemblyOnly verifies public-only binaries work through both CLI
// selectors while typed commands reject them before constructing domain types.
func TestDasmAssemblyOnly(t *testing.T) {
	path := assemblyOnlyFixture(t)
	previousInput := inputDir
	inputDir = filepath.Dir(path)
	t.Cleanup(func() { inputDir = previousInput })
	for _, tc := range []struct {
		name, want, wantError string
		args                  []string
	}{
		{name: "named", args: []string{"asm", "--exe", path, "--name", "CMaxMines", "--show-offsets"}, want: "CALLF     CalcPlanetMaxPop"},
		{name: "address", args: []string{"asm", "--exe", path, "--address", "000a:7248", "--length", "187"}, want: "decode window: 187 bytes"},
		{name: "catalog", args: []string{"functions", "--exe", path}, want: "CMaxMines (_CMaxMines)"},
		{name: "decompile with exe", args: []string{"region", "--exe", path, "--name", "CMaxMines"}, wantError: "--exe supports assembly-only commands"},
		{name: "typed input", args: []string{"sem", "--name", "CMaxMines"}, wantError: "lacks detailed procedure/type records"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			command := newDasmCmd()
			command.SilenceUsage, command.SilenceErrors = true, true
			command.SetArgs(tc.args)
			var out strings.Builder
			command.SetOut(&out)
			command.SetErr(io.Discard)
			err := command.Execute()
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("error=%v, want %q", err, tc.wantError)
				}
			} else if err != nil || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("error=%v, output lacks %q:\n%s", err, tc.want, out.String())
			}
		})
	}
}
