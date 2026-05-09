package lint

import (
	"strings"
	"testing"

	"concourseviz/internal/analyzer"
	"concourseviz/internal/models"
)

func TestRun(t *testing.T) {
	t.Parallel()

	p := models.Pipeline{
		Resources: []models.Resource{
			{Name: "repo", Type: "git"},
			{Name: "unused", Type: "s3"},
		},
		Jobs: []models.Job{
			{
				Name: "build",
				Plan: []map[string]any{
					{"get": "repo", "passed": []any{"a", "b", "c", "d"}},
					{"task": "unit"},
				},
			},
		},
	}

	report := analyzer.Inspect(p)
	issues := Run(p, report)

	if len(issues) < 4 {
		t.Fatalf("issues count = %d, want >= 4", len(issues))
	}

	out := Format(issues)
	if !strings.Contains(out, "unused-resource") {
		t.Fatalf("formatted output missing expected rule: %s", out)
	}
}

