package lifetime_cache

import (
	"sync"
	"time"
)

type entry[V any] struct {
	mutex sync.Mutex
	value V
	built time.Time
	held  bool
}
