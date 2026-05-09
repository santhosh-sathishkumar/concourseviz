package graph

import (
	"sort"

	"concourseviz/internal/models"
)

type NodeType string

const (
	NodeJob      NodeType = "job"
	NodeResource NodeType = "resource"
)

type Node struct {
	ID   string
	Name string
	Type NodeType
}

type Edge struct {
	From string
	To   string
	Kind string
}

type Graph struct {
	Nodes map[string]Node
	Edges []Edge
}

func Build(p models.Pipeline) *Graph {
	g := &Graph{Nodes: map[string]Node{}, Edges: []Edge{}}

	for _, r := range p.Resources {
		g.addResource(r.Name)
	}
	for _, j := range p.Jobs {
		g.addJob(j.Name)
	}

	seen := map[string]struct{}{}
	for _, j := range p.Jobs {
		gets, puts := extractJobResourceRefs(j.Plan)
		for name := range gets {
			g.addResource(name)
			key := edgeKey(resourceID(name), jobID(j.Name), "get")
			if _, ok := seen[key]; ok {
				continue
			}
			g.Edges = append(g.Edges, Edge{From: resourceID(name), To: jobID(j.Name), Kind: "get"})
			seen[key] = struct{}{}
		}

		for name := range puts {
			g.addResource(name)
			key := edgeKey(jobID(j.Name), resourceID(name), "put")
			if _, ok := seen[key]; ok {
				continue
			}
			g.Edges = append(g.Edges, Edge{From: jobID(j.Name), To: resourceID(name), Kind: "put"})
			seen[key] = struct{}{}
		}
	}

	sort.Slice(g.Edges, func(i, j int) bool {
		if g.Edges[i].From == g.Edges[j].From {
			if g.Edges[i].To == g.Edges[j].To {
				return g.Edges[i].Kind < g.Edges[j].Kind
			}
			return g.Edges[i].To < g.Edges[j].To
		}
		return g.Edges[i].From < g.Edges[j].From
	})

	return g
}

func (g *Graph) JobNames() []string {
	out := []string{}
	for _, n := range g.Nodes {
		if n.Type == NodeJob {
			out = append(out, n.Name)
		}
	}
	sort.Strings(out)
	return out
}

func (g *Graph) ResourceNames() []string {
	out := []string{}
	for _, n := range g.Nodes {
		if n.Type == NodeResource {
			out = append(out, n.Name)
		}
	}
	sort.Strings(out)
	return out
}

func (g *Graph) ConsumedResources(jobName string) []string {
	job := jobID(jobName)
	set := map[string]struct{}{}
	for _, e := range g.Edges {
		if e.Kind != "get" || e.To != job {
			continue
		}
		n := g.Nodes[e.From]
		if n.Type == NodeResource {
			set[n.Name] = struct{}{}
		}
	}
	return sorted(set)
}

func (g *Graph) ProducedResources(jobName string) []string {
	job := jobID(jobName)
	set := map[string]struct{}{}
	for _, e := range g.Edges {
		if e.Kind != "put" || e.From != job {
			continue
		}
		n := g.Nodes[e.To]
		if n.Type == NodeResource {
			set[n.Name] = struct{}{}
		}
	}
	return sorted(set)
}

func (g *Graph) addJob(name string) {
	id := jobID(name)
	g.Nodes[id] = Node{ID: id, Name: name, Type: NodeJob}
}

func (g *Graph) addResource(name string) {
	id := resourceID(name)
	g.Nodes[id] = Node{ID: id, Name: name, Type: NodeResource}
}

func extractJobResourceRefs(plan []map[string]any) (map[string]struct{}, map[string]struct{}) {
	gets := map[string]struct{}{}
	puts := map[string]struct{}{}

	var walk func(any)
	walk = func(v any) {
		m, ok := v.(map[string]any)
		if !ok {
			return
		}

		if s, ok := m["get"].(string); ok && s != "" {
			gets[s] = struct{}{}
		}
		if s, ok := m["put"].(string); ok && s != "" {
			puts[s] = struct{}{}
		}

		for _, k := range []string{"do", "aggregate", "steps"} {
			if arr, ok := m[k].([]any); ok {
				for _, it := range arr {
					walk(it)
				}
			}
		}

		if ip, ok := m["in_parallel"]; ok {
			switch t := ip.(type) {
			case []any:
				for _, it := range t {
					walk(it)
				}
			case map[string]any:
				if steps, ok := t["steps"].([]any); ok {
					for _, it := range steps {
						walk(it)
					}
				}
			}
		}

		for _, k := range []string{"try", "ensure", "on_success", "on_failure", "on_error", "on_abort"} {
			if nested, ok := m[k].(map[string]any); ok {
				walk(nested)
			}
		}
	}

	for _, st := range plan {
		walk(st)
	}

	return gets, puts
}

func jobID(name string) string      { return "job:" + name }
func resourceID(name string) string { return "resource:" + name }
func edgeKey(from, to, kind string) string {
	return from + "->" + to + ":" + kind
}

func sorted(in map[string]struct{}) []string {
	out := make([]string, 0, len(in))
	for k := range in {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

