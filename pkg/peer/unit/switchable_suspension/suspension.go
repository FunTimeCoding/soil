package switchable_suspension

import (
	"sync"
	"time"
)

type Suspension struct {
	mutex     sync.Mutex
	suspended bool
	resumed   time.Time
}
