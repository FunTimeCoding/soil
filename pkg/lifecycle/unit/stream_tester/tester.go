package stream_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"net/http"
	"testing"
)

type Tester struct {
	Notifier  *notifier.Notifier
	Reporter  *memory.Memory
	Ended     chan struct{}
	render    func(http.ResponseWriter, http.Flusher, *stream_event.Event)
	secure    bool
	protected bool
	wrap      []func(http.Handler) http.Handler
	t         *testing.T
}
