package goanalyze

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze/option"
)

func Run(o *option.Analyze) (bool, error) {
	r, e := Analyze(o)

	if e != nil {
		return false, e
	}

	return output.PrintResults(r.Entries, o.Summary), nil
}
