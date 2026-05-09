package export

import (
	"fmt"
	"strings"

	"concourseviz/internal/graph"
)

func Mermaid(g *graph.Graph) string {
	var b strings.Builder
	b.WriteString("graph TD\n")

	for _, name := range g.ResourceNames() {
		fmt.Fprintf(&b, "  %s[%q]\n", nodeID("resource", name), "resource: "+name)
	}
	for _, name := range g.JobNames() {
		fmt.Fprintf(&b, "  %s[%q]\n", nodeID("job", name), "job: "+name)
	}

	for _, e := range g.Edges {
		fmt.Fprintf(&b, "  %s -->|%s| %s\n", idToMermaid(e.From), e.Kind, idToMermaid(e.To))
	}

	b.WriteString("  classDef resource fill:#e8f4ff,stroke:#4a90e2,stroke-width:1px;\n")
	b.WriteString("  classDef job fill:#eafaea,stroke:#2f855a,stroke-width:1px;\n")
	for _, name := range g.ResourceNames() {
		fmt.Fprintf(&b, "  class %s resource;\n", nodeID("resource", name))
	}
	for _, name := range g.JobNames() {
		fmt.Fprintf(&b, "  class %s job;\n", nodeID("job", name))
	}

	return b.String()
}

func idToMermaid(id string) string {
	switch {
	case strings.HasPrefix(id, "resource:"):
		return nodeID("resource", strings.TrimPrefix(id, "resource:"))
	case strings.HasPrefix(id, "job:"):
		return nodeID("job", strings.TrimPrefix(id, "job:"))
	default:
		return sanitize(id)
	}
}

func nodeID(prefix, name string) string {
	return sanitize(prefix + "_" + name)
}

func sanitize(s string) string {
	replacer := strings.NewReplacer(
		"-", "_",
		"/", "_",
		".", "_",
		" ", "_",
	)
	return replacer.Replace(s)
}

