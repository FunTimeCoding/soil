package lifetime_cache

import (
	"sync"
	"time"
)

type Cache[V any] struct {
	lifetime time.Duration
	clock    func() time.Time
	mutex    sync.Mutex
	entries  map[string]*entry[V]
}
