package cleaner_tester

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/tab_tracker_tester"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/whitelist_tester"
	"testing"
	"time"
)

func New(t *testing.T) *Tester {
	t.Helper()

	return &Tester{
		Client:    mock_client.New(),
		Tabs:      tab_tracker_tester.New(t, 15*time.Second),
		Whitelist: whitelist_tester.New(t),
		t:         t,
	}
}
