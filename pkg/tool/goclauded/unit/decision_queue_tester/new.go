package decision_queue_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/decision_queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_store_tester"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	n := mock_notifier.New()
	s := decision_store_tester.New(t)
	result := &Tester{
		t:        t,
		Notifier: n,
		store:    s,
		pulses:   map[string][]string{},
	}
	result.Service = decision_queue.New(
		s.Store,
		n,
		s.Clock(),
		func(_ context.Context, session string, body string) error {
			result.mutex.Lock()
			defer result.mutex.Unlock()
			result.pulses[session] = append(result.pulses[session], body)

			return nil
		},
	)

	return result
}
