package compare_report

import (
	"github.com/funtimecoding/soil/pkg/salt/types/analysis"
	"github.com/funtimecoding/soil/pkg/salt/types/orphan_report"
	"github.com/funtimecoding/soil/pkg/salt/types/snapshot_origin"
)

func New(
	base *analysis.Analysis,
	head *analysis.Analysis,
	facts []*snapshot_origin.Origin,
) *Report {
	result := &Report{
		Facts:             append([]*snapshot_origin.Origin{}, facts...),
		Base:              orphan_report.NewSummary(base),
		Head:              orphan_report.NewSummary(head),
		DeletedStates:     added(allStates(head), allStates(base)),
		LostReached:       added(head.Reached, base.Reached),
		LostPossible:      added(head.Possible, base.Possible),
		RenderLost:        renderChanges(base.Renders, head.Renders),
		RenderGained:      renderChanges(head.Renders, base.Renders),
		NewFails:          newFailures(base.Fails, head.Fails),
		NewMissing:        added(base.Missing, head.Missing),
		NewUnreached:      added(base.Unreached, head.Unreached),
		NewUnreachedFiles: added(base.UnreachedFiles, head.UnreachedFiles),
		NewDanglingStates: addedRecords(
			base.DanglingStates,
			head.DanglingStates,
		),
		NewDanglingFiles: addedRecords(
			base.DanglingFiles,
			head.DanglingFiles,
		),
		NewDanglingRequisites: addedRecords(
			base.DanglingRequisites,
			head.DanglingRequisites,
		),
		NewUnparsed: addedRecords(base.Unparsed, head.Unparsed),
	}
	result.Clean = result.clean()

	return result
}
