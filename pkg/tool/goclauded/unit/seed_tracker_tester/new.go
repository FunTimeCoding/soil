package seed_tracker_tester

import (
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/seed_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_store_tester"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	n := mock_notifier.New()
	s := seed_store_tester.New(t)

	return &Tester{
		t:        t,
		Service:  seed_tracker.New(s.Store, n),
		Notifier: n,
		store:    s,
	}
}
