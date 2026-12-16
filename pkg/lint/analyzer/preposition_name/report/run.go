package report

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/preposition_name/report/option"
	"github.com/funtimecoding/soil/pkg/notation"
)

func Run(o *option.Report) error {
	v, failed, e := collect(o)

	if e != nil {
		return e
	}

	if o.Notation {
		console.Line(notation.Encode(v, false))

		return nil
	}

	printFailed(failed)

	if o.List {
		printList(v)
	} else {
		printSummary(v)
	}

	return nil
}
