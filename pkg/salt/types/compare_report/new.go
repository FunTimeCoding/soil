package compare_report

import (
	"github.com/funtimecoding/soil/pkg/salt/types/analysis"
	"github.com/funtimecoding/soil/pkg/salt/types/orphan_report"
)

func New(
	before *analysis.Analysis,
	after *analysis.Analysis,
) *Report {
	result := &Report{
		Before:            orphan_report.NewSummary(before),
		After:             orphan_report.NewSummary(after),
		DeletedStates:     added(allStates(after), allStates(before)),
		LostReached:       added(after.Reached, before.Reached),
		LostPossible:      added(after.Possible, before.Possible),
		NewMissing:        added(before.Missing, after.Missing),
		NewUnreached:      added(before.Unreached, after.Unreached),
		NewUnreachedFiles: added(before.UnreachedFiles, after.UnreachedFiles),
		NewDanglingStates: addedDangling(
			before.DanglingStates,
			after.DanglingStates,
		),
		NewDanglingFiles: addedDangling(
			before.DanglingFiles,
			after.DanglingFiles,
		),
	}
	result.Clean = result.clean()

	return result
}
