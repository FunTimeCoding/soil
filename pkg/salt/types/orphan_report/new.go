package orphan_report

import "github.com/funtimecoding/soil/pkg/salt/types/analysis"

func New(a *analysis.Analysis) *Report {
	return &Report{
		Summary:            NewSummary(a),
		Unreached:          a.Unreached,
		UnreachedFiles:     a.UnreachedFiles,
		Possible:           a.Possible,
		Missing:            a.Missing,
		DeadEnvironments:   a.DeadEnvironments,
		DanglingStates:     a.DanglingStates,
		DanglingFiles:      a.DanglingFiles,
		DanglingRequisites: a.DanglingRequisites,
		Unparsed:           a.Unparsed,
		IdleEntries:        a.IdleEntries,
		Unrendered:         a.Unrendered,
		NeverFires:         a.NeverFires,
		Fails:              a.Fails,
	}
}
