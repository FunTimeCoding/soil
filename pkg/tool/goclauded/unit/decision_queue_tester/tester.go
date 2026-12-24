package decision_queue_tester

import (
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/decision_queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_store_tester"
	"sync"
	"testing"
)

type Tester struct {
	Service  *decision_queue.Service
	Notifier *mock_notifier.Notifier
	store    *decision_store_tester.Tester
	mutex    sync.Mutex
	pulses   map[string][]string
	t        *testing.T
}
