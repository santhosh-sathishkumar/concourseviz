package export

import (
	"strings"
	"testing"

	"concourseviz/internal/graph"
	"concourseviz/internal/models"
)

func TestSVG(t *testing.T) {
	t.Parallel()

	p := models.Pipeline{
		Resources: []models.Resource{
			{Name: "repo", Type: "git"},
			{Name: "image", Type: "registry-image"},
		},
		Jobs: []models.Job{
			{Name: "build", Plan: []map[string]any{{"get": "repo"}, {"put": "image"}}},
		},
	}
	g := graph.Build(p)

	got := SVG(g)
	if !strings.HasPrefix(got, "<svg") {
		t.Fatalf("svg output should start with <svg, got: %s", got)
	}
	if !strings.Contains(got, `class="job"`) {
		t.Fatalf("svg output missing job node class: %s", got)
	}
	if !strings.Contains(got, `class="resource"`) {
		t.Fatalf("svg output missing resource node class: %s", got)
	}
	if !strings.Contains(got, `marker-end="url(#arrowGet)"`) {
		t.Fatalf("svg output missing get edge marker: %s", got)
	}
	if !strings.Contains(got, `marker-end="url(#arrowPut)"`) {
		t.Fatalf("svg output missing put edge marker: %s", got)
	}
}

func TestSVG_EmptyGraph(t *testing.T) {
	t.Parallel()

	g := &graph.Graph{Nodes: map[string]graph.Node{}, Edges: []graph.Edge{}}
	got := SVG(g)
	if !strings.Contains(got, "No graph nodes found") {
		t.Fatalf("empty graph svg should contain fallback text, got: %s", got)
	}
}

