package traffic_observer

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/metric/constant"
	"net/http"
)

func route(q *http.Request) string {
	return cmp.Or(q.Pattern, constant.UnmatchedRoute)
}
