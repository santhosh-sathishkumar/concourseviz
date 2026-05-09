package cli

import (
	"concourseviz/internal/graph"
	"concourseviz/internal/models"
	"concourseviz/internal/parser"
)

func load(path string) (models.Pipeline, *graph.Graph, error) {
	p, err := parser.ParseFile(path)
	if err != nil {
		return models.Pipeline{}, nil, err
	}
	return p, graph.Build(p), nil
}

