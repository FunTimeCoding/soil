package turn_scheduler

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/turn_scheduler/waiter"
	"sync"
	"time"
)

type Scheduler struct {
	mutex   sync.Mutex
	busy    bool
	waiting map[string][]*waiter.Waiter
	order   []string
	bound   time.Duration
}
