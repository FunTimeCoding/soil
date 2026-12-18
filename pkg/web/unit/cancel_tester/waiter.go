package cancel_tester

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/stopping"
	"net/http"
	"time"
)

func Waiter(seen chan<- error) http.Handler {
	return stopping.Cancel(
		http.HandlerFunc(
			func(
				_ http.ResponseWriter,
				q *http.Request,
			) {
				select {
				case <-q.Context().Done():
					seen <- q.Context().Err()
				case <-time.After(constant.CancelTestWait):
					seen <- nil
				}
			},
		),
	)
}
