package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"time"
)

func historyStart(
	r v1.RuntimeinfoResult,
	e error,
	now time.Time,
) time.Time {
	reach := constant.HistoryReach

	if e == nil {
		if d, okay := retention(r.StorageRetention); okay && d < reach {
			reach = d
		}
	}

	return now.Add(-reach)
}
