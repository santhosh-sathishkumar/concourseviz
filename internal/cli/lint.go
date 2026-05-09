package cli

import (
	"fmt"

	"concourseviz/internal/analyzer"
	"concourseviz/internal/lint"
	"github.com/spf13/cobra"
)

func newLintCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "lint <pipeline.yml>",
		Short: "Lint a pipeline for common anti-patterns",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, _, err := load(args[0])
			if err != nil {
				return err
			}

			report := analyzer.Inspect(p)
			issues := lint.Run(p, report)
			fmt.Print(lint.Format(issues))

			if len(issues) > 0 {
				return fmt.Errorf("lint found %d issue(s)", len(issues))
			}
			return nil
		},
	}
}

