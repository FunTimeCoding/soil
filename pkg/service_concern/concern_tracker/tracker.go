package concern_tracker

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker/concern_kind"
	"sync"
	"time"
)

type Tracker struct {
	clock func() time.Time
	page  string
	mutex sync.RWMutex
	kinds []*concern_kind.Kind
}
