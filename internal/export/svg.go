package export

import (
	"fmt"
	"sort"
	"strings"

	"concourseviz/internal/graph"
)

type svgNode struct {
	id    string
	label string
	kind  graph.NodeType
	rank  int
	x     int
	y     int
	w     int
	h     int
}

func SVG(g *graph.Graph) string {
	nodes := layoutNodes(g)
	if len(nodes) == 0 {
		return emptySVG()
	}

	nodeByID := make(map[string]svgNode, len(nodes))
	maxX := 0
	maxY := 0
	for _, n := range nodes {
		nodeByID[n.id] = n
		if n.x+n.w > maxX {
			maxX = n.x + n.w
		}
		if n.y+n.h > maxY {
			maxY = n.y + n.h
		}
	}

	canvasW := maxX + 80
	canvasH := maxY + 60

	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", canvasW, canvasH, canvasW, canvasH)
	b.WriteString("  <defs>\n")
	b.WriteString("    <style>\n")
	b.WriteString("      .bg { fill: #253649; }\n")
	b.WriteString("      .job { fill: #42c676; stroke: #42c676; stroke-width: 1; rx: 6; }\n")
	b.WriteString("      .resource { fill: #112436; stroke: #1f3245; stroke-width: 1; rx: 6; }\n")
	b.WriteString("      .jobText { font-family: Menlo, Monaco, Consolas, monospace; font-size: 14px; font-weight: 700; fill: #eef8ee; }\n")
	b.WriteString("      .resourceText { font-family: Menlo, Monaco, Consolas, monospace; font-size: 14px; font-weight: 700; fill: #f1f4f7; }\n")
	b.WriteString("      .edgeGet { stroke: #6f8398; stroke-width: 3; fill: none; stroke-linecap: round; }\n")
	b.WriteString("      .edgePut { stroke: #58d48a; stroke-width: 3; fill: none; stroke-linecap: round; }\n")
	b.WriteString("      .edgeDashed { stroke-dasharray: 8 8; }\n")
	b.WriteString("    </style>\n")
	b.WriteString("    <marker id=\"arrowGet\" markerWidth=\"10\" markerHeight=\"10\" refX=\"9\" refY=\"3\" orient=\"auto\">\n")
	b.WriteString("      <path d=\"M0,0 L9,3 L0,6 z\" fill=\"#6f8398\" />\n")
	b.WriteString("    </marker>\n")
	b.WriteString("    <marker id=\"arrowPut\" markerWidth=\"10\" markerHeight=\"10\" refX=\"9\" refY=\"3\" orient=\"auto\">\n")
	b.WriteString("      <path d=\"M0,0 L9,3 L0,6 z\" fill=\"#58d48a\" />\n")
	b.WriteString("    </marker>\n")
	b.WriteString("  </defs>\n")
	fmt.Fprintf(&b, "  <rect class=\"bg\" x=\"0\" y=\"0\" width=\"%d\" height=\"%d\" />\n", canvasW, canvasH)

	for _, e := range sortedEdges(g.Edges) {
		from, okFrom := nodeByID[e.From]
		to, okTo := nodeByID[e.To]
		if !okFrom || !okTo {
			continue
		}
		x1 := from.x + from.w
		y1 := from.y + from.h/2
		x2 := to.x
		y2 := to.y + to.h/2
		c1x := x1 + 40
		c2x := x2 - 40
		path := fmt.Sprintf("M %d %d C %d %d, %d %d, %d %d", x1, y1, c1x, y1, c2x, y2, x2, y2)
		if e.Kind == "get" {
			fmt.Fprintf(&b, "  <path class=\"edgeGet\" d=\"%s\" marker-end=\"url(#arrowGet)\" />\n", path)
		} else {
			fmt.Fprintf(&b, "  <path class=\"edgePut\" d=\"%s\" marker-end=\"url(#arrowPut)\" />\n", path)
		}
	}

	for _, n := range nodes {
		class := "resource"
		textClass := "resourceText"
		if n.kind == graph.NodeJob {
			class = "job"
			textClass = "jobText"
		}
		fmt.Fprintf(&b, "  <rect class=\"%s\" x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" />\n", class, n.x, n.y, n.w, n.h)
		textX := n.x + 14
		textY := n.y + n.h/2 + 5
		fmt.Fprintf(&b, "  <text class=\"%s\" x=\"%d\" y=\"%d\">%s</text>\n", textClass, textX, textY, escapeXML(n.label))
	}

	b.WriteString("</svg>\n")
	return b.String()
}

func layoutNodes(g *graph.Graph) []svgNode {
	ids := make([]string, 0, len(g.Nodes))
	for id := range g.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	rank := computeRanks(ids, g.Edges)
	cols := map[int][]svgNode{}
	maxRank := 0
	for _, id := range ids {
		n := g.Nodes[id]
		label := n.Name
		width := nodeWidth(label)
		col := rank[id]
		if col > maxRank {
			maxRank = col
		}
		cols[col] = append(cols[col], svgNode{id: id, label: label, kind: n.Type, rank: col, w: width, h: 48})
	}

	for r := 0; r <= maxRank; r++ {
		sort.Slice(cols[r], func(i, j int) bool {
			if cols[r][i].kind != cols[r][j].kind {
				return cols[r][i].kind < cols[r][j].kind
			}
			return cols[r][i].label < cols[r][j].label
		})
	}

	const (
		left  = 40
		top   = 40
		xGap  = 260
		yGap  = 70
		nodeH = 48
		vPad  = 18
	)

	nodes := make([]svgNode, 0, len(ids))
	for r := 0; r <= maxRank; r++ {
		for i, n := range cols[r] {
			n.x = left + r*xGap
			n.y = top + i*(nodeH+yGap) + vPad
			nodes = append(nodes, n)
		}
	}

	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].rank == nodes[j].rank {
			if nodes[i].kind == nodes[j].kind {
				return nodes[i].label < nodes[j].label
			}
			return nodes[i].kind < nodes[j].kind
		}
		return nodes[i].rank < nodes[j].rank
	})

	return nodes
}

func computeRanks(ids []string, edges []graph.Edge) map[string]int {
	rank := map[string]int{}
	for _, id := range ids {
		rank[id] = 0
	}

	for i := 0; i < len(ids); i++ {
		changed := false
		for _, e := range edges {
			fromRank, okFrom := rank[e.From]
			toRank, okTo := rank[e.To]
			if !okFrom || !okTo {
				continue
			}
			if fromRank+1 > toRank {
				rank[e.To] = fromRank + 1
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	return rank
}

func nodeWidth(label string) int {
	w := 30 + len(label)*9
	if w < 140 {
		w = 140
	}
	if w > 320 {
		w = 320
	}
	return w
}

func sortedEdges(edges []graph.Edge) []graph.Edge {
	out := append([]graph.Edge{}, edges...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].From == out[j].From {
			if out[i].To == out[j].To {
				return out[i].Kind < out[j].Kind
			}
			return out[i].To < out[j].To
		}
		return out[i].From < out[j].From
	})
	return out
}

func escapeXML(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return replacer.Replace(s)
}

func emptySVG() string {
	return "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"640\" height=\"160\" viewBox=\"0 0 640 160\">\n" +
		"  <rect x=\"0\" y=\"0\" width=\"640\" height=\"160\" fill=\"#253649\" />\n" +
		"  <text x=\"24\" y=\"84\" font-family=\"Menlo, Monaco, Consolas, monospace\" font-size=\"18\" fill=\"#f1f4f7\">No graph nodes found</text>\n" +
		"</svg>\n"
}
