package matched

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"github.com/funtimecoding/soil/pkg/vulnerability/debian/tracker"
)

func New(
	v *system.System,
	trackers []*tracker.Tracker,
	scores uint64,
) *Matched {
	return &Matched{Updated: v.UpdateTime, Trackers: trackers, Scores: scores}
}
