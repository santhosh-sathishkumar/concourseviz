package cli

import (
	"fmt"

	"concourseviz/internal/analyzer"
	"github.com/spf13/cobra"
)

func newStatsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stats <pipeline.yml>",
		Short: "Show pipeline dependency and lint-oriented stats",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, g, err := load(args[0])
			if err != nil {
				return err
			}

			report := analyzer.Inspect(p)
			stats := analyzer.ComputeStats(p, g, report)
			fmt.Print(analyzer.FormatStats(stats))
			return nil
		},
	}
}

