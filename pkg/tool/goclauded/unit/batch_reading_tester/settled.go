package batch_reading_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/batch_reading"
	"time"
)

func Settled(now time.Time) *batch_reading.Reading {
	r := batch_reading.New()
	r.Unpulsed = 1
	r.OldestInputTime = now.Add(-constant.BatchQuietWindow - time.Minute)
	r.NewestInputTime = now.Add(-constant.BatchQuietWindow - time.Minute)

	return r
}
