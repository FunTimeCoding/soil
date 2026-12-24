package seed_tracker_tester

import (
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/seed_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_store_tester"
	"testing"
)

type Tester struct {
	Service  *seed_tracker.Service
	Notifier *mock_notifier.Notifier
	store    *seed_store_tester.Tester
	t        *testing.T
}
