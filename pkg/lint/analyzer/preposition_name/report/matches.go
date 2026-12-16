package report

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/preposition_name/report/option"
	"github.com/funtimecoding/soil/pkg/lint/types/preposition_finding"
)

func matches(
	f *preposition_finding.Finding,
	o *option.Report,
) bool {
	return (o.Kind == "" || string(f.Kind) == o.Kind) &&
		(o.Word == "" || f.Word == o.Word) &&
		(o.Scope == "" || string(f.Scope) == o.Scope)
}
