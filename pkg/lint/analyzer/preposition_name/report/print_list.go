package report

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/lint/types/preposition_finding"
)

func printList(v []*preposition_finding.Finding) {
	for _, f := range v {
		console.Format(
			"%s:%d  %s %q  %s %s  %d references  %s\n",
			f.Path,
			f.Line,
			f.Name,
			f.Word,
			f.Kind,
			f.Scope,
			f.References,
			f.Detail,
		)
	}
}
