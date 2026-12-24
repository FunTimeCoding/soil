package batch_reading

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"time"
)

func (r *Reading) Action(now time.Time) constant.BatchAction {
	if r.Unpulsed == 0 || r.Closed {
		return constant.BatchDrop
	}

	if now.Sub(r.NewestInputTime) < constant.BatchQuietWindow &&
		now.Sub(r.OldestInputTime) < constant.BatchMaximumHold {
		return constant.BatchHold
	}

	return constant.BatchSend
}
