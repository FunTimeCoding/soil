package gofix

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/errors"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/concern"
)

func (r *run) formatPass(
	patterns []string,
	directory string,
) {
	if len(patterns) == 0 {
		patterns = []string{goModConstant.AllPackages}
	}

	all, _ := r.remembered(directory, patterns)

	for _, name := range formatFiles(all) {
		source, e := r.workspace.Read(name)

		if e != nil {
			errors.Printf("read %s: %s\n", name, e)

			continue
		}

		f, e := formatFile(name, source)

		if e != nil {
			errors.Printf("format %s: %s\n", name, e)

			continue
		}

		if bytes.Equal(f.Source, source) {
			continue
		}

		for _, c := range f.Changes {
			r.results.AddConcern(
				concern.NewLine(
					c.Kind,
					c.Message,
					name,
					c.Line,
					"",
					!r.workspace.Diff(),
				),
			)
		}

		if !f.Converged {
			errors.Printf("format fix did not converge for %s\n", name)
		}

		if e = r.workspace.Write(name, f.Source); e != nil {
			errors.Printf("write %s: %s\n", name, e)
		}
	}
}
