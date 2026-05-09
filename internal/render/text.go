package render

import (
	"fmt"
	"sort"
	"strings"

	"concourseviz/internal/graph"
)

// JobSummary renders per-job consumed and produced resources.
func JobSummary(g *graph.Graph) string {
	var b strings.Builder
	for _, job := range g.JobNames() {
		consumes := joinOrNone(g.ConsumedResources(job))
		produces := joinOrNone(g.ProducedResources(job))
		fmt.Fprintf(&b, "job %s\n", job)
		fmt.Fprintf(&b, "  consumes: %s\n", consumes)
		fmt.Fprintf(&b, "  produces: %s\n", produces)
	}
	return b.String()
}

// Flow renders an ASCII edge flow for resources and jobs.
func Flow(g *graph.Graph) string {
	var b strings.Builder
	b.WriteString("Pipeline flow\n")
	b.WriteString("-------------\n")

	type row struct {
		from     string
		to       string
		kind     string
		fromType graph.NodeType
	}

	rows := make([]row, 0, len(g.Edges))
	for _, e := range g.Edges {
		from := g.Nodes[e.From]
		rows = append(rows, row{
			from:     nodeLabel(g, e.From),
			to:       nodeLabel(g, e.To),
			kind:     e.Kind,
			fromType: from.Type,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].fromType != rows[j].fromType {
			return nodeTypeOrder(rows[i].fromType) < nodeTypeOrder(rows[j].fromType)
		}
		if rows[i].from == rows[j].from {
			if rows[i].to == rows[j].to {
				return rows[i].kind < rows[j].kind
			}
			return rows[i].to < rows[j].to
		}
		return rows[i].from < rows[j].from
	})

	for _, r := range rows {
		fmt.Fprintf(&b, "%s --%s--> %s\n", r.from, r.kind, r.to)
	}

	if len(rows) == 0 {
		b.WriteString("(no dependency edges found)\n")
	}

	return b.String()
}

func nodeTypeOrder(t graph.NodeType) int {
	if t == graph.NodeResource {
		return 0
	}
	if t == graph.NodeJob {
		return 1
	}
	return 2
}

func nodeLabel(g *graph.Graph, id string) string {
	n, ok := g.Nodes[id]
	if !ok {
		return id
	}
	if n.Type == graph.NodeJob {
		return "[job] " + n.Name
	}
	if n.Type == graph.NodeResource {
		return "[res] " + n.Name
	}
	return n.Name
}

func joinOrNone(items []string) string {
	if len(items) == 0 {
		return "(none)"
	}
	return strings.Join(items, ", ")
}
