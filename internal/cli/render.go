package cli

import (
	"fmt"
	"strings"

	"concourseviz/internal/render"
	"github.com/spf13/cobra"
)

func newRenderCmd() *cobra.Command {
	var view string

	cmd := &cobra.Command{
		Use:   "render <pipeline.yml>",
		Short: "Render pipeline visualization in terminal",
		Long:  "Render pipeline as a terminal flow graph or per-job dependency summary.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, g, err := load(args[0])
			if err != nil {
				return err
			}

			switch strings.ToLower(view) {
			case "flow":
				fmt.Print(render.Flow(g))
			case "jobs", "summary":
				fmt.Print(render.JobSummary(g))
			default:
				return fmt.Errorf("unsupported render view %q (supported: flow, jobs)", view)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&view, "view", "flow", "Render view: flow|jobs")
	return cmd
}
