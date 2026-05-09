package analyzer

import (
	"fmt"
	"sort"
	"strings"

	"concourseviz/internal/graph"
	"concourseviz/internal/models"
)

const DefaultPassedCutoff = 3

type JobInsight struct {
	HasTimeout bool
	HasRetry   bool
	PassedDeps int
	Gets       map[string]struct{}
	Puts       map[string]struct{}
}

type Report struct {
	ByJob         map[string]JobInsight
	UsedResources map[string]int
}

type Stats struct {
	JobCount              int
	ResourceCount         int
	EdgeCount             int
	JobsMissingTimeout    int
	JobsMissingRetry      int
	UnusedResourceCount   int
	ExcessiveSerialJobs   int
	ExcessiveSerialCutoff int
}

func Inspect(p models.Pipeline) Report {
	r := Report{
		ByJob:         make(map[string]JobInsight, len(p.Jobs)),
		UsedResources: map[string]int{},
	}

	for _, j := range p.Jobs {
		insight := inspectJob(j.Plan)
		r.ByJob[j.Name] = insight
		for name := range insight.Gets {
			r.UsedResources[name]++
		}
		for name := range insight.Puts {
			r.UsedResources[name]++
		}
	}

	return r
}

func ComputeStats(p models.Pipeline, g *graph.Graph, report Report) Stats {
	s := Stats{
		JobCount:              len(p.Jobs),
		ResourceCount:         len(p.Resources),
		EdgeCount:             len(g.Edges),
		ExcessiveSerialCutoff: DefaultPassedCutoff,
	}

	for _, job := range sortedJobs(report) {
		insight := report.ByJob[job]
		if !insight.HasTimeout {
			s.JobsMissingTimeout++
		}
		if !insight.HasRetry {
			s.JobsMissingRetry++
		}
		if insight.PassedDeps > s.ExcessiveSerialCutoff {
			s.ExcessiveSerialJobs++
		}
	}

	for _, res := range p.Resources {
		if report.UsedResources[res.Name] == 0 {
			s.UnusedResourceCount++
		}
	}

	return s
}

func FormatStats(s Stats) string {
	lines := []string{
		fmt.Sprintf("jobs: %d", s.JobCount),
		fmt.Sprintf("resources: %d", s.ResourceCount),
		fmt.Sprintf("graph edges: %d", s.EdgeCount),
		fmt.Sprintf("jobs missing timeout: %d", s.JobsMissingTimeout),
		fmt.Sprintf("jobs missing retry (attempts > 1): %d", s.JobsMissingRetry),
		fmt.Sprintf("unused resources: %d", s.UnusedResourceCount),
		fmt.Sprintf("jobs with excessive serial dependencies (> %d): %d", s.ExcessiveSerialCutoff, s.ExcessiveSerialJobs),
	}
	return strings.Join(lines, "\n") + "\n"
}

func sortedJobs(r Report) []string {
	out := make([]string, 0, len(r.ByJob))
	for name := range r.ByJob {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func inspectJob(plan []map[string]any) JobInsight {
	out := JobInsight{
		Gets: map[string]struct{}{},
		Puts: map[string]struct{}{},
	}
	passedSet := map[string]struct{}{}

	var walk func(any)
	walk = func(v any) {
		m, ok := v.(map[string]any)
		if !ok {
			return
		}

		if _, ok := m["timeout"]; ok {
			out.HasTimeout = true
		}
		if attempts, ok := intValue(m["attempts"]); ok && attempts > 1 {
			out.HasRetry = true
		}

		if name, ok := m["get"].(string); ok && name != "" {
			out.Gets[name] = struct{}{}
			if passed, ok := m["passed"].([]any); ok {
				for _, p := range passed {
					if up, ok := p.(string); ok && up != "" {
						passedSet[up] = struct{}{}
					}
				}
			}
		}
		if name, ok := m["put"].(string); ok && name != "" {
			out.Puts[name] = struct{}{}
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
	out.PassedDeps = len(passedSet)

	return out
}

func intValue(v any) (int, bool) {
	switch t := v.(type) {
	case int:
		return t, true
	case int8:
		return int(t), true
	case int16:
		return int(t), true
	case int32:
		return int(t), true
	case int64:
		return int(t), true
	case uint:
		return int(t), true
	case uint8:
		return int(t), true
	case uint16:
		return int(t), true
	case uint32:
		return int(t), true
	case uint64:
		return int(t), true
	default:
		return 0, false
	}
}

