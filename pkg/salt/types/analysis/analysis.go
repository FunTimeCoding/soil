package analysis

import (
	"github.com/funtimecoding/soil/pkg/salt/types/dangling"
	"github.com/funtimecoding/soil/pkg/salt/types/dangling_requisite"
	"github.com/funtimecoding/soil/pkg/salt/types/minion_key"
	"github.com/funtimecoding/soil/pkg/salt/types/parse_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/render_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/silent_edge"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
)

type Analysis struct {
	Reached            []string
	Possible           []string
	Unreached          []string
	Missing            []string
	UnreachedFiles     []string
	DeadEnvironments   []string
	DanglingStates     []*dangling.Dangling
	DanglingFiles      []*dangling.Dangling
	DanglingRequisites []*dangling_requisite.Requisite
	Unparsed           []*parse_failure.Failure
	Blocking           []*parse_failure.Failure
	IdleEntries        []*top_entry.Entry
	Unrendered         []string
	NeverFires         []*silent_edge.Edge
	Fails              []*render_failure.Failure
	Renders            map[minion_key.Key]map[string]bool
}
