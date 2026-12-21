package tab_tracker

import (
	"sync"
	"time"
)

type Tracker struct {
	delay    time.Duration
	clock    func() time.Time
	mutex    sync.Mutex
	hosts    map[string]string
	origins  map[string]map[string]bool
	pending  map[string]time.Time
	cleaners map[string]bool
}
