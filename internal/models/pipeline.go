package models

// Pipeline captures only the Concourse fields needed for phase 1 analysis.
type Pipeline struct {
	Resources []Resource `yaml:"resources"`
	Jobs      []Job      `yaml:"jobs"`
}

type Resource struct {
	Name   string         `yaml:"name"`
	Type   string         `yaml:"type"`
	Source map[string]any `yaml:"source"`
}

type Job struct {
	Name         string           `yaml:"name"`
	Serial       bool             `yaml:"serial"`
	SerialGroups []string         `yaml:"serial_groups"`
	Plan         []map[string]any `yaml:"plan"`
}

