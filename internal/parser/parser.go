package parser

import (
	"fmt"
	"os"

	"concourseviz/internal/models"
	"gopkg.in/yaml.v3"
)

func ParseFile(path string) (models.Pipeline, error) {
	var p models.Pipeline

	b, err := os.ReadFile(path)
	if err != nil {
		return p, fmt.Errorf("read pipeline file %q: %w", path, err)
	}

	if err := yaml.Unmarshal(b, &p); err != nil {
		return p, fmt.Errorf("parse pipeline yaml %q: %w", path, err)
	}

	if p.Jobs == nil {
		p.Jobs = []models.Job{}
	}
	if p.Resources == nil {
		p.Resources = []models.Resource{}
	}

	return p, nil
}

