package cli

import (
	"fmt"
	"strings"

	"concourseviz/internal/export"
	"github.com/spf13/cobra"
)

func newExportCmd() *cobra.Command {
	var format string

	cmd := &cobra.Command{
		Use:   "export <pipeline.yml>",
		Short: "Export pipeline graph to external formats",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, g, err := load(args[0])
			if err != nil {
				return err
			}
			switch strings.ToLower(format) {
			case "mermaid":
				fmt.Print(export.Mermaid(g))
				return nil
			case "svg":
				fmt.Print(export.SVG(g))
				return nil
			default:
				return fmt.Errorf("unsupported format %q (supported: mermaid, svg)", format)
			}
		},
	}

	cmd.Flags().StringVar(&format, "format", "mermaid", "Export format (mermaid|svg)")
	return cmd
}
