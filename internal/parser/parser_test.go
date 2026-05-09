package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	file := filepath.Join(dir, "pipeline.yml")
	content := `resources:
  - name: repo
    type: git
    source:
      uri: https://example.com/repo.git
jobs:
  - name: build
    plan:
      - get: repo
      - task: unit
        timeout: 10m
`
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	p, err := ParseFile(file)
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}

	if got, want := len(p.Resources), 1; got != want {
		t.Fatalf("resources count = %d, want %d", got, want)
	}
	if got, want := len(p.Jobs), 1; got != want {
		t.Fatalf("jobs count = %d, want %d", got, want)
	}
	if p.Jobs[0].Name != "build" {
		t.Fatalf("job name = %q, want build", p.Jobs[0].Name)
	}
}

func TestParseFile_Missing(t *testing.T) {
	t.Parallel()

	_, err := ParseFile("/no/such/file.yml")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

