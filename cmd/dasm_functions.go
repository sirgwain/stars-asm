package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

// newDasmFunctionsCmd lists public and discovered code entries without requiring types.
func newDasmFunctionsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "functions",
		Short: "List named and discovered assembly code entries",
		RunE: func(cmd *cobra.Command, args []string) error {
			var out strings.Builder
			fmt.Fprintln(&out, "Address    Window  Origin       Name / aliases")
			for _, f := range assemblyProgram.Functions {
				fmt.Fprintf(&out, "%s  %6d  %-11s  %s", f.Addr, f.End-f.Addr.Off, f.Origin, f.Name)
				if len(f.Aliases) > 0 {
					fmt.Fprintf(&out, " (%s)", strings.Join(f.Aliases, ", "))
				}
				fmt.Fprintln(&out)
			}
			fmt.Fprintf(&out, "\n%d code entries; windows are inferred unless procedure records are available.\n", len(assemblyProgram.Functions))
			_, err := io.WriteString(cmd.OutOrStdout(), out.String())
			return err
		},
	}
}
