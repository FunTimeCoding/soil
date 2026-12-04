package orphan_report

import (
	"github.com/funtimecoding/soil/pkg/salt/types/dangling"
	"github.com/funtimecoding/soil/pkg/salt/types/dangling_requisite"
	"github.com/funtimecoding/soil/pkg/salt/types/parse_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/render_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/silent_edge"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
)

type Report struct {
	Summary            *Summary                        `json:"summary"`
	Unreached          []string                        `json:"unreached"`
	UnreachedFiles     []string                        `json:"unreached_files"`
	Possible           []string                        `json:"possible"`
	Missing            []string                        `json:"missing"`
	DeadEnvironments   []string                        `json:"dead_environments"`
	DanglingStates     []*dangling.Dangling            `json:"dangling_states"`
	DanglingFiles      []*dangling.Dangling            `json:"dangling_files"`
	DanglingRequisites []*dangling_requisite.Requisite `json:"dangling_requisites"`
	Unparsed           []*parse_failure.Failure        `json:"unparsed"`
	IdleEntries        []*top_entry.Entry              `json:"idle_entries"`
	Unrendered         []string                        `json:"unrendered"`
	NeverFires         []*silent_edge.Edge             `json:"never_fires"`
	Fails              []*render_failure.Failure       `json:"fails"`
}
