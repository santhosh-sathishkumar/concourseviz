package lint

import (
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"

	"concourseviz/internal/analyzer"
	"concourseviz/internal/models"
)

type Severity string

const (
	SeverityWarning Severity = "warning"
)

type Issue struct {
	Rule     string
	Severity Severity
	Scope    string
	Message  string
}

func Run(p models.Pipeline, report analyzer.Report) []Issue {
	issues := []Issue{}

	for _, r := range p.Resources {
		if report.UsedResources[r.Name] == 0 {
			issues = append(issues, Issue{
				Rule:     "unused-resource",
				Severity: SeverityWarning,
				Scope:    "resource:" + r.Name,
				Message:  "resource is declared but never referenced by any job",
			})
		}
	}

	jobs := make([]string, 0, len(report.ByJob))
	for name := range report.ByJob {
		jobs = append(jobs, name)
	}
	sort.Strings(jobs)

	for _, name := range jobs {
		ji := report.ByJob[name]
		if !ji.HasRetry {
			issues = append(issues, Issue{
				Rule:     "missing-retry",
				Severity: SeverityWarning,
				Scope:    "job:" + name,
				Message:  "job has no retry strategy (attempts > 1)",
			})
		}
		if !ji.HasTimeout {
			issues = append(issues, Issue{
				Rule:     "missing-timeout",
				Severity: SeverityWarning,
				Scope:    "job:" + name,
				Message:  "job has no timeout configured",
			})
		}
		if ji.PassedDeps > analyzer.DefaultPassedCutoff {
			issues = append(issues, Issue{
				Rule:     "excessive-serial-dependencies",
				Severity: SeverityWarning,
				Scope:    "job:" + name,
				Message:  fmt.Sprintf("job depends on %d upstream jobs via passed constraints", ji.PassedDeps),
			})
		}
	}

	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Scope == issues[j].Scope {
			return issues[i].Rule < issues[j].Rule
		}
		return issues[i].Scope < issues[j].Scope
	})

	return issues
}

func Format(issues []Issue) string {
	if len(issues) == 0 {
		return "No lint issues found.\n"
	}

	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 8, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "SEVERITY\tRULE\tSCOPE\tMESSAGE")
	for _, i := range issues {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", i.Severity, i.Rule, i.Scope, i.Message)
	}
	_ = tw.Flush()

	_, _ = fmt.Fprintf(&b, "\n%d issue(s) found.\n", len(issues))
	return b.String()
}

