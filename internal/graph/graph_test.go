package graph

import (
	"testing"

	"concourseviz/internal/models"
)

func TestBuildDeduplicatesEdges(t *testing.T) {
	t.Parallel()

	p := models.Pipeline{
		Resources: []models.Resource{{Name: "repo", Type: "git"}},
		Jobs: []models.Job{
			{
				Name: "build",
				Plan: []map[string]any{
					{"get": "repo"},
					{"get": "repo"},
					{"put": "repo"},
				},
			},
		},
	}

	g := Build(p)
	if len(g.Edges) != 2 {
		t.Fatalf("edges count = %d, want 2", len(g.Edges))
	}

	consumes := g.ConsumedResources("build")
	if len(consumes) != 1 || consumes[0] != "repo" {
		t.Fatalf("consumes = %v, want [repo]", consumes)
	}
	produces := g.ProducedResources("build")
	if len(produces) != 1 || produces[0] != "repo" {
		t.Fatalf("produces = %v, want [repo]", produces)
	}
}

