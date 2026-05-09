# Architecture

`concourseviz` is organized by internal boundaries so each concern can evolve independently:

- `cmd/concourseviz`: CLI entrypoint only
- `internal/cli`: Cobra command wiring and command-specific behavior
- `internal/parser`: YAML decode + file error handling
- `internal/models`: minimal phase-1 domain model
- `internal/graph`: deterministic dependency graph extraction
- `internal/analyzer`: derived metrics and job/resource insights
- `internal/lint`: anti-pattern rules over analyzer report
- `internal/render`: terminal output formatting
- `internal/export`: Mermaid rendering for docs and PR discussions

## Data Flow

1. Parse pipeline YAML (`parser`)
2. Build graph (`graph`)
3. Analyze derived metadata (`analyzer`)
4. Route into command output:
   - render -> terminal renderer
   - lint -> lint rule engine
   - stats -> stats formatter
   - export -> Mermaid exporter

This keeps parsing and graph extraction reusable for future output modes (JSON, DOT, TUI).

