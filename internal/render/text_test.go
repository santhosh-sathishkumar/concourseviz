package render

import (
	"strings"
	"testing"

	"concourseviz/internal/graph"
	"concourseviz/internal/models"
)

func TestFlow(t *testing.T) {
	t.Parallel()

	p := models.Pipeline{
		Resources: []models.Resource{{Name: "repo", Type: "git"}, {Name: "image", Type: "registry-image"}},
		Jobs:      []models.Job{{Name: "build", Plan: []map[string]any{{"get": "repo"}, {"put": "image"}}}},
	}
	g := graph.Build(p)

	out := Flow(g)
	if !strings.Contains(out, "Pipeline flow") {
		t.Fatalf("missing flow header: %s", out)
	}
	if !strings.Contains(out, "[res] repo --get--> [job] build") {
		t.Fatalf("missing get edge visualization: %s", out)
	}
	if !strings.Contains(out, "[job] build --put--> [res] image") {
		t.Fatalf("missing put edge visualization: %s", out)
	}
}

func TestJobSummary(t *testing.T) {
	t.Parallel()

	p := models.Pipeline{
		Resources: []models.Resource{{Name: "repo", Type: "git"}},
		Jobs:      []models.Job{{Name: "build", Plan: []map[string]any{{"get": "repo"}}}},
	}
	g := graph.Build(p)

	out := JobSummary(g)
	if !strings.Contains(out, "job build") {
		t.Fatalf("missing job in summary: %s", out)
	}
	if !strings.Contains(out, "consumes: repo") {
		t.Fatalf("missing consumes row: %s", out)
	}
}
