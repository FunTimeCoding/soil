package compare_report

import (
	"github.com/funtimecoding/soil/pkg/salt/types/analysis"
	"github.com/funtimecoding/soil/pkg/salt/types/orphan_report"
	"github.com/funtimecoding/soil/pkg/salt/types/snapshot_origin"
)

func New(
	before *analysis.Analysis,
	after *analysis.Analysis,
	facts []*snapshot_origin.Origin,
) *Report {
	result := &Report{
		Facts:             append([]*snapshot_origin.Origin{}, facts...),
		Before:            orphan_report.NewSummary(before),
		After:             orphan_report.NewSummary(after),
		DeletedStates:     added(allStates(after), allStates(before)),
		LostReached:       added(after.Reached, before.Reached),
		LostPossible:      added(after.Possible, before.Possible),
		RenderLost:        renderChanges(before.Renders, after.Renders),
		RenderGained:      renderChanges(after.Renders, before.Renders),
		NewFails:          newFailures(before.Fails, after.Fails),
		NewMissing:        added(before.Missing, after.Missing),
		NewUnreached:      added(before.Unreached, after.Unreached),
		NewUnreachedFiles: added(before.UnreachedFiles, after.UnreachedFiles),
		NewDanglingStates: addedRecords(
			before.DanglingStates,
			after.DanglingStates,
		),
		NewDanglingFiles: addedRecords(
			before.DanglingFiles,
			after.DanglingFiles,
		),
		NewDanglingRequisites: addedRecords(
			before.DanglingRequisites,
			after.DanglingRequisites,
		),
		NewUnparsed: addedRecords(before.Unparsed, after.Unparsed),
	}
	result.Clean = result.clean()

	return result
}
