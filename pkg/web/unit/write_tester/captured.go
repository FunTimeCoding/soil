package write_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/unit/failing_writer"
	"github.com/funtimecoding/soil/pkg/web/unit/view_tester"
	"net/http"
	"net/http/httptest"
	"testing"
)

func Captured(
	t *testing.T,
	failure error,
	write func(w http.ResponseWriter),
) int {
	t.Helper()
	r := memory.New()
	view_tester.New().Recovery(r)(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				write(w)
			},
		),
	).ServeHTTP(
		failing_writer.New(failure),
		httptest.NewRequest(http.MethodGet, constant.RootPath, nil),
	)

	return len(r.Events())
}
