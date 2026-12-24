package request_context_tester

import (
	"github.com/funtimecoding/soil/pkg/web/request_context"
	"net/http"
	"net/http/httptest"
	"strings"
)

func Delivery(
	body string,
	h http.Header,
) *request_context.Context {
	q := httptest.NewRequest(http.MethodPost, "/hook", strings.NewReader(body))
	q.Header = h

	return request_context.New(httptest.NewRecorder(), q)
}
