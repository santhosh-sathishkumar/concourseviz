# Examples

## Render flow graph (default)

```bash
go run ./cmd/concourseviz render ./examples/pipeline-basic.yml
```

## Render job summary view

```bash
go run ./cmd/concourseviz render ./examples/pipeline-basic.yml --view jobs
```

## Export SVG image (Concourse-style)

```bash
go run ./cmd/concourseviz export ./examples/pipeline-basic.yml --format svg > ./docs/images/pipeline-basic.svg
```

![Pipeline SVG example](./images/pipeline-basic.svg)

## Lint (expect non-zero exit code)

```bash
go run ./cmd/concourseviz lint ./examples/pipeline-lint-fail.yml
```

## Stats

```bash
go run ./cmd/concourseviz stats ./examples/pipeline-basic.yml
```

## Export Mermaid

```bash
go run ./cmd/concourseviz export ./examples/pipeline-basic.yml --format mermaid > pipeline.mmd
```

You can paste Mermaid output into GitHub markdown or Mermaid Live Editor.
