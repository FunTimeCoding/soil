package recorder

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	"sync"
	"time"
)

type Recorder struct {
	store     *store.Store
	retention time.Duration
	mutex     sync.Mutex
}
