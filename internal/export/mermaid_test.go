package export

import (
	"strings"
	"testing"

	"concourseviz/internal/graph"
	"concourseviz/internal/models"
)

func TestMermaid(t *testing.T) {
	t.Parallel()

	p := models.Pipeline{
		Resources: []models.Resource{{Name: "app-src", Type: "git"}},
		Jobs:      []models.Job{{Name: "build", Plan: []map[string]any{{"get": "app-src"}}}},
	}
	g := graph.Build(p)

	got := Mermaid(g)
	if !strings.HasPrefix(got, "graph TD") {
		t.Fatalf("mermaid output should start with graph TD, got: %s", got)
	}
	if !strings.Contains(got, "resource_app_src") {
		t.Fatalf("expected sanitized node id in output, got: %s", got)
	}
}
