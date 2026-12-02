package orphan_report

import "github.com/funtimecoding/soil/pkg/salt/types/analysis"

func NewSummary(a *analysis.Analysis) *Summary {
	return &Summary{
		Reached:        len(a.Reached),
		Possible:       len(a.Possible),
		Unreached:      len(a.Unreached),
		Missing:        len(a.Missing),
		UnreachedFiles: len(a.UnreachedFiles),
		DanglingStates: len(a.DanglingStates),
		DanglingFiles:  len(a.DanglingFiles),
	}
}
