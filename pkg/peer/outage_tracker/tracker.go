package outage_tracker

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/peer_state"
	"sync"
	"sync/atomic"
	"time"
)

type Tracker struct {
	states      map[string]*peer_state.State
	refused     map[string]bool
	reporter    face.Reporter
	clock       func() time.Time
	suspension  face.Suspension
	application bool
	mutex       sync.Mutex
	claimed     atomic.Bool
}
