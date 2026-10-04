package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/sirgwain/stars-asm/dasm/stars"
	"github.com/sirgwain/stars-asm/dasm/stars/asm"
	"github.com/sirgwain/stars-asm/dasm/typeinfo"
	"github.com/spf13/cobra"
)

// newDasmAsmCmd creates the typed or assembly-only function listing command.
func newDasmAsmCmd() *cobra.Command {
	var showBytes bool
	var showOffsets bool
	var rawOperands bool
	var address string
	var length uint32

	cmd := &cobra.Command{
		Use:   "asm",
		Short: "dump asm",
		Long:  `Dump the assembly for a function`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if assemblyExe != "" {
				var f asm.AssemblyFunction
				if address != "" {
					parts := strings.Split(address, ":")
					if len(parts) != 2 {
						return fmt.Errorf("--address must be hexadecimal segment:offset, e.g. 0008:46c8")
					}
					seg, err := strconv.ParseUint(parts[0], 16, 16)
					if err != nil {
						return fmt.Errorf("--address segment: %w", err)
					}
					off, err := strconv.ParseUint(parts[1], 16, 16)
					if err != nil {
						return fmt.Errorf("--address offset: %w", err)
					}
					f, err = assemblyProgram.FunctionAt(typeinfo.Addr{Seg: uint16(seg), Off: uint32(off)}, length)
					if err != nil {
						return err
					}
				} else {
					entry, err := assemblyProgram.FindFunction(funcName)
					if err != nil {
						return err
					}
					f, err = assemblyProgram.FunctionAt(entry.Addr, length)
					if err != nil {
						return err
					}
				}
				if cmd.Flags().Changed("length") && length == 0 {
					return fmt.Errorf("--length must be positive")
				}
				if fromAddr != 0 && (fromAddr < f.Addr.Off || fromAddr >= f.End) || toAddr != 0 && (toAddr <= f.Addr.Off || toAddr > f.End) || fromAddr != 0 && toAddr != 0 && fromAddr >= toAddr {
					return fmt.Errorf("--from/--to must select a nonempty range within %s:%04x", f.Addr, f.End)
				}
				return assemblyProgram.WriteAssembly(cmd.OutOrStdout(), f, asm.AssemblyOptions{ShowBytes: showBytes, ShowOffsets: showOffsets, RawOperands: rawOperands, From: fromAddr, To: toAddr})
			}
			if address != "" || cmd.Flags().Changed("length") {
				return fmt.Errorf("--address and --length require --exe for assembly-only inspection")
			}

			f := sdb.GetFunction(funcName)
			if f == nil {
				return fmt.Errorf("proc %q not found", funcName)
			}

			opt := stars.DumpAsmOptions{
				DumpOptions: buildDasmDumpOptions(fromAddr, toAddr),
				ShowBytes:   showBytes,
				ShowOffsets: showOffsets,
				RawOperands: rawOperands,
			}
			opt.DumpOptions.PreserveJumps = rawOperands

			if err := stars.DumpFuncDetail(cmd.OutOrStdout(), img, f, stars.FuncDetailOptions{
				CommentStyle: stars.FuncDetailCommentAsm,
				ShowColor:    showColor,
			}); err != nil {
				return err
			}

			if err := stars.DumpFuncAsm(cmd.OutOrStdout(), img, sdb, f, opt); err != nil {
				return fmt.Errorf("dump asm: %v", err)
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&showBytes, "show-bytes", false, "show raw instruction bytes in ASM output")
	cmd.Flags().BoolVar(&showOffsets, "show-offsets", false, "show instruction offsets in ASM output")
	cmd.Flags().BoolVar(&rawOperands, "raw", false, "show raw operands")
	cmd.Flags().StringVar(&address, "address", "", "assembly-only hexadecimal NE segment:offset (requires --exe)")
	cmd.Flags().Uint32Var(&length, "length", 0, "assembly-only decode window in bytes; default uses inferred boundaries")

	return cmd
}
