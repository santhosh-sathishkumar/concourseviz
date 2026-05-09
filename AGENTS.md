# concourseviz Implementation Instructions

You are a senior Staff-level Platform Engineer and Go developer.

Build a production-quality CLI named `concourseviz` to analyze, visualize, and optimize Concourse CI pipelines.

## 1) Product Scope

### Objectives
1. Parse Concourse pipeline YAML files
2. Build dependency graphs between jobs/resources
3. Visualize pipeline flow in terminal-friendly format
4. Detect common pipeline issues and anti-patterns
5. Export Mermaid diagrams
6. Provide actionable optimization insights

### Non-goals (for initial phase)
- No web UI
- No persistent datastore
- No speculative AI features
- No plugin system unless required by concrete use case

---

## 2) Tech & Constraints

- Language: Go (idiomatic, modern, production style)
- CLI: Cobra
- Config: Viper
- YAML parsing: `gopkg.in/yaml.v3`
- Keep dependencies minimal
- BubbleTea can be added later (optional)
- Prefer composition over inheritance-like abstractions
- Add interfaces only where they improve testability or decoupling

---

## 3) Project Layout

Use this package structure:

- `cmd/concourseviz` - CLI entrypoint
- `internal/models` - Concourse domain structs
- `internal/parser` - YAML decode/validation
- `internal/graph` - DAG construction and traversal
- `internal/analyzer` - metrics, insights, aggregation
- `internal/lint` - anti-pattern checks/rules
- `internal/render` - terminal visualization
- `internal/export` - Mermaid and future formats
- `pkg` - only for reusable public packages (avoid unless needed)

---

## 4) Initial Commands (must exist)

1. `concourseviz render pipeline.yml`
2. `concourseviz lint pipeline.yml`
3. `concourseviz stats pipeline.yml`
4. `concourseviz export pipeline.yml --format mermaid`

Expected behavior:
- Human-readable output by default
- Non-zero exit code when lint findings exist (configurable later)
- Helpful error messages for invalid input and unsupported formats

---

## 5) Core Features (Phase 1)

### Parsing
- Parse pipeline YAML into internal models for:
    - resources
    - jobs
    - job plans/steps
- Handle nested step structures (`do`, `in_parallel`, hooks, etc.) as needed for dependency extraction

### Graph
- Build DAG-like representation of:
    - resource -> job edges (`get`)
    - job -> resource edges (`put`)
- Deduplicate edges
- Keep graph APIs deterministic for tests

### Terminal Render
- Show per-job dependencies:
    - consumed resources
    - produced resources
- Keep output compact and stable (sorted)

### Lint Rules
Implement these first:
1. Unused resources
2. Missing retries (`attempts > 1` absent on meaningful steps)
3. Missing timeouts
4. Excessive serial dependencies (too many `passed` constraints)

### Export
- Mermaid graph export (`graph TD`)
- Safe node IDs and readable labels

---

## 6) Engineering Standards

- Keep functions small and focused
- Avoid giant files; split by concern
- Use table-driven tests where practical
- Prefer explicit errors with context (`fmt.Errorf("...: %w", err)`)
- Keep logs structured (`log/slog` is preferred)
- Keep sorting deterministic in output paths
- Add comments only where logic is non-obvious

---

## 7) Quality Gates

Before considering a phase complete:

1. `go test ./...` passes
2. `go vet ./...` has no actionable issues
3. CLI help text is clear for all commands
4. Invalid YAML and missing file errors are well handled
5. Outputs are deterministic (stable ordering)

---

## 8) Delivery Workflow

For each increment:
1. Explain folder structure impact
2. Implement files step-by-step
3. Add/adjust tests
4. Verify compile/test
5. Document command usage and examples

Do not overengineer. Optimize for maintainability and practical platform-engineering value.

---

## 9) Definition of Done (Phase 1)

Phase 1 is done when:
- All four CLI commands work end-to-end on sample pipelines
- DAG extraction is correct for common get/put usage
- Lint rules report expected issues
- Mermaid export is usable in Markdown viewers
- Tests cover parser, graph extraction, and lint checks
- Code is clean, modular, and production-readable
