package release

import (
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"time"
)

func moment(t *time.Time) string {
	if t == nil {
		return "never"
	}

	return t.Format(timeConstant.DateMinute)
}
