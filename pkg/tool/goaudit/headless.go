package goaudit

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"io/fs"
)

func headless(
	root string,
	v fs.FS,
	e []*scan.Service,
	identityWarnings []*concern.Concern,
) *output.Results {
	r := output.NewResultsWithDirectory(root)

	for _, s := range e {
		for _, c := range s.Concerns {
			r.AddConcern(c)
		}
	}

	for _, c := range identityWarnings {
		r.AddConcern(c)
	}

	for _, c := range scan.MissingSentry(v) {
		r.AddConcern(c)
	}

	for _, c := range scan.MisplacedTests(v) {
		r.AddConcern(c)
	}

	for _, c := range scan.StrayHelpers(v) {
		r.AddConcern(c)
	}

	for _, c := range scan.ConstantPlacement(v) {
		r.AddConcern(c)
	}

	for _, c := range scan.ClientConstants(v) {
		r.AddConcern(c)
	}

	return r
}
