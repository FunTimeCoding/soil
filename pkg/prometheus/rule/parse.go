package rule

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"strings"
)

func (r *Rule) parse() *Rule {
	if r.RawAlert == nil {
		return r
	}

	a := r.RawAlert.Annotations
	r.Severity = string(r.RawAlert.Labels[constant.SeverityKey])
	r.Summary = string(a[constant.SummaryKey])
	r.Description = strings.TrimSpace(string(a[constant.DescriptionKey]))
	r.Runbook = string(a[constant.RunbookKey])

	if r.Runbook == "" {
		r.Runbook = string(a[constant.DocumentationKey])
	}

	return r
}
