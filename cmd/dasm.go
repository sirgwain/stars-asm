package cmd

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/sirgwain/stars-asm/dasm/stars"
	"github.com/sirgwain/stars-asm/dasm/stars/asm"
	"github.com/sirgwain/stars-asm/dasm/starsenv"
	"github.com/spf13/cobra"
)

func buildDasmDumpOptions(fromAddr, toAddr uint32) stars.DumpOptions {
	return stars.DumpOptions{
		FromAddr:  fromAddr,
		ToAddr:    toAddr,
		ShowColor: showColor,
	}
}

var funcName string
var fromAddr uint32
var toAddr uint32
var assemblyProgram *asm.Program
var assemblyExe string

// addDasmNameFlags adds exclusive name aliases and any additional selectors.
func addDasmNameFlags(cmd *cobra.Command, alternatives ...string) {
	cmd.Flags().StringVarP(&funcName, "name", "n", "", "the function to disassemble")
	cmd.Flags().StringVarP(&funcName, "func", "f", "", "the function to disassemble")
	cmd.Flags().StringVarP(&funcName, "proc", "p", "", "the function to disassemble")
	selectors := append([]string{"func", "proc", "name"}, alternatives...)
	cmd.MarkFlagsMutuallyExclusive(selectors...)
	cmd.MarkFlagsOneRequired(selectors...)
}

// addDasmFuncFlags adds the function name flags and the --from/--to address
// range flags.
func addDasmFuncFlags(cmd *cobra.Command, fromHex, toHex *string, alternatives ...string) {
	addDasmNameFlags(cmd, alternatives...)
	cmd.Flags().StringVar(fromHex, "from", "", "start address in hex (e.g. b0a2); with --asm/--sem, restricts output to this block")
	cmd.Flags().StringVar(toHex, "to", "", "end label/address in hex; labels include the final block, non-label addresses are exclusive")
}

func newDasmCmd() *cobra.Command {
	var fromHex string
	var toHex string
	cmd := &cobra.Command{
		Use:   "dasm",
		Short: "Disassemble",
		Long:  `Root command for disassembling functions`,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if err := logPreRun(cmd, args); err != nil {
				return err
			}
			if cmd.Flags().Changed("exe") && assemblyExe == "" {
				return fmt.Errorf("--exe requires an executable path")
			}
			if assemblyExe != "" && cmd.Name() != "asm" && cmd.Name() != "functions" {
				return fmt.Errorf("--exe supports assembly-only commands: dasm asm and dasm functions")
			}
			if assemblyExe != "" || cmd.Name() == "functions" {
				exe := assemblyExe
				if exe == "" {
					exe = filepath.Join(inputDir, "stars.exe")
				}
				exports, err := filepath.Glob(filepath.Join(inputDir, "*.exports"))
				if err != nil {
					return err
				}
				assemblyProgram, err = asm.OpenProgram(exe, exports...)
				if err != nil {
					return err
				}
			} else {
				env, err := starsenv.LoadStars(starsenv.Options{InputDir: inputDir})
				if err != nil {
					return err
				}
				img, sdb, starsEnv = env.Image, env.SDB, env
			}

			// allow L_ style labels
			fromHex = strings.ReplaceAll(fromHex, "L_", "")
			toHex = strings.ReplaceAll(toHex, "L_", "")
			fromAddr, toAddr = 0, 0

			if fromHex != "" {
				v, err := strconv.ParseUint(fromHex, 16, 32)
				if err != nil {
					return fmt.Errorf("--from: invalid hex address %q: %v", fromHex, err)
				}
				fromAddr = uint32(v)
			}
			if toHex != "" {
				v, err := strconv.ParseUint(toHex, 16, 32)
				if err != nil {
					return fmt.Errorf("--to: invalid hex address %q: %v", toHex, err)
				}
				toAddr = uint32(v)
			}

			return nil
		},
	}
	cmd.PersistentFlags().StringVar(&assemblyExe, "exe", "", "NE executable for assembly-only inspection, without typed overrides")

	asmCmd := newDasmAsmCmd()
	cfgCmd := newDasmCfgCmd()
	effectsCmd := newDasmEffectsCmd()
	semCmd := newDasmSemCmd()
	irCmd := newDasmIRCmd()
	graphCmd := newDasmGraphCmd()
	addDasmFuncFlags(asmCmd, &fromHex, &toHex, "address")
	addDasmFuncFlags(cfgCmd, &fromHex, &toHex)
	addDasmFuncFlags(effectsCmd, &fromHex, &toHex)
	addDasmFuncFlags(semCmd, &fromHex, &toHex)
	addDasmFuncFlags(irCmd, &fromHex, &toHex)
	addDasmFuncFlags(graphCmd, &fromHex, &toHex)

	cmd.AddCommand(asmCmd)
	cmd.AddCommand(newDasmFunctionsCmd())
	cmd.AddCommand(cfgCmd)
	cmd.AddCommand(effectsCmd)
	cmd.AddCommand(semCmd)
	cmd.AddCommand(irCmd)
	cmd.AddCommand(graphCmd)
	regionCmd := newDasmRegionCmd()
	addDasmNameFlags(regionCmd)
	cmd.AddCommand(regionCmd)
	cmd.AddCommand(newDasmAllCmd())
	cmd.AddCommand(newDasmNegIdxCmd())
	cmd.AddCommand(newDasmStructCmd())
	return cmd
}

func init() {
	rootCmd.AddCommand(newDasmCmd())
}
