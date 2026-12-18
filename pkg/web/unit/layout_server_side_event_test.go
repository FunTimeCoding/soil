package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServerSideEventOpensWithoutWrites(t *testing.T) {
	server := httptest.NewServer(
		layout.HandleServerSideEvent(
			notifier.New(),
			func(
				http.ResponseWriter,
				http.Flusher,
				*stream_event.Event,
			) {
			},
		),
	)
	defer server.Close()
	response, e := requester_tester.New(t, server.URL).
		WithClient(server.Client()).
		Exchange(t.Context(), request.Get(constant.RootPath))
	errors.PanicOnError(e)
	defer errors.PanicClose(response.Body)
	assert.Integer(t, http.StatusOK, response.StatusCode)
	assert.String(
		t,
		"text/event-stream",
		response.Header.Get(constant.ContentTypeHeader),
	)
}
