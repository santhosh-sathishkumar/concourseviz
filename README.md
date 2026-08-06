# concourseviz

`concourseviz` is a production-oriented CLI to analyze, visualize, and optimize Concourse CI pipelines.

## Project directory

This repository is intended to be cloned and used from any local path.

Example:

- `/path/to/concourseviz`

## Key capabilities (Phase 1)

- Parse Concourse pipeline YAML files
- Build deterministic resource/job dependency graph
- Render terminal flow visualization (ASCII graph)
- Export real image visualization as SVG (Concourse-style layout)
- Lint common anti-patterns
- Export Mermaid diagrams (`graph TD`)
- Produce practical stats for pipeline quality discussions

## Project layout

- `cmd/concourseviz`: binary entrypoint
- `internal/models`: pipeline domain structures
- `internal/parser`: YAML decode and validation
- `internal/graph`: DAG-like dependency extraction
- `internal/analyzer`: stats and insights
- `internal/lint`: lint rules
- `internal/render`: terminal output
- `internal/export`: Mermaid and SVG exporters

## Install and run

A `Makefile` wraps the common workflows — run `make` (or `make help`) to list all targets:

```bash
make build     # build bin/concourseviz
make test      # run the test suite
make lint      # gofmt check + go vet + golangci-lint (if installed)
make verify    # full pre-commit gate: lint, test, build
make install   # install the binary onto GOPATH/bin
```

Or use the Go toolchain directly:

```bash
go mod tidy
go test ./...
go build ./cmd/concourseviz
go install ./cmd/concourseviz
```

The repository includes a `go.work` file so builds stay scoped to this module even when the repo is cloned inside a larger Go workspace.

Run commands:

```bash
./concourseviz render ./examples/pipeline-basic.yml
./concourseviz render ./examples/pipeline-basic.yml --view jobs
./concourseviz lint ./examples/pipeline-basic.yml
./concourseviz stats ./examples/pipeline-basic.yml
./concourseviz export ./examples/pipeline-basic.yml --format mermaid
./concourseviz export ./examples/pipeline-basic.yml --format svg > pipeline.svg
```

If you built with default output path from `go build ./cmd/concourseviz`, the binary name may vary by environment. You can always use `go run`:

```bash
go run ./cmd/concourseviz render ./examples/pipeline-basic.yml
```

## Command reference

### Render

```bash
concourseviz render pipeline.yml
concourseviz render pipeline.yml --view flow
concourseviz render pipeline.yml --view jobs
```

- `flow` (default): ASCII graph-style edge flow
- `jobs`: per-job consumed/produced resources

### Lint

```bash
concourseviz lint pipeline.yml
```

Rules:

- `unused-resource`
- `missing-retry`
- `missing-timeout`
- `excessive-serial-dependencies`

Returns non-zero exit status if any issue is found.

### Stats

```bash
concourseviz stats pipeline.yml
```

Displays counts for jobs/resources/edges and quality indicators.

### Export

```bash
concourseviz export pipeline.yml --format mermaid
concourseviz export pipeline.yml --format svg > pipeline.svg
```

Current format support:

- `mermaid`
- `svg`

## License and notices

- `LICENSE`: Apache-2.0
- `NOTICE`: attribution notice
- `THIRD_PARTY_LICENSES.md`: dependency license inventory

## Publish to GitHub

See `docs/github-publish.md` for step-by-step publishing instructions.

## Examples and docs

- `examples/pipeline-basic.yml`
- `examples/pipeline-lint-fail.yml`
- `docs/architecture.md`
- `docs/examples.md`
- `docs/github-publish.md`
- `docs/images/flow.svg`
- `docs/images/pipeline-basic.svg`
- `docs/images/sample-mermaid.mmd`

## Development quality gates

```bash
go test ./...
go vet ./...
```

This repository targets deterministic output ordering and explicit errors with context.
