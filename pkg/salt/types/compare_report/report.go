package compare_report

import (
	"github.com/funtimecoding/soil/pkg/salt/types/dangling"
	"github.com/funtimecoding/soil/pkg/salt/types/dangling_requisite"
	"github.com/funtimecoding/soil/pkg/salt/types/orphan_report"
	"github.com/funtimecoding/soil/pkg/salt/types/parse_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/render_change"
	"github.com/funtimecoding/soil/pkg/salt/types/render_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/snapshot_origin"
)

type Report struct {
	Clean                 bool                            `json:"clean"`
	Facts                 []*snapshot_origin.Origin       `json:"facts"`
	Before                *orphan_report.Summary          `json:"before"`
	After                 *orphan_report.Summary          `json:"after"`
	DeletedStates         []string                        `json:"deleted_states"`
	LostReached           []string                        `json:"lost_reached"`
	LostPossible          []string                        `json:"lost_possible"`
	RenderLost            []*render_change.Change         `json:"render_lost"`
	RenderGained          []*render_change.Change         `json:"render_gained"`
	NewFails              []*render_failure.Failure       `json:"new_fails"`
	NewMissing            []string                        `json:"new_missing"`
	NewUnreached          []string                        `json:"new_unreached"`
	NewUnreachedFiles     []string                        `json:"new_unreached_files"`
	NewDanglingStates     []*dangling.Dangling            `json:"new_dangling_states"`
	NewDanglingFiles      []*dangling.Dangling            `json:"new_dangling_files"`
	NewDanglingRequisites []*dangling_requisite.Requisite `json:"new_dangling_requisites"`
	NewUnparsed           []*parse_failure.Failure        `json:"new_unparsed"`
}
