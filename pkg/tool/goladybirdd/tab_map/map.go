package tab_map

import (
	"sync"
	"time"
)

type Map struct {
	delay    time.Duration
	clock    func() time.Time
	mutex    sync.Mutex
	hosts    map[string]string
	origins  map[string]map[string]bool
	pending  map[string]time.Time
	cleaners map[string]bool
}
