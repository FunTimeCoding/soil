package turn_scheduler

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/turn_scheduler/waiter"
	"time"
)

func New(bound time.Duration) *Scheduler {
	return &Scheduler{waiting: map[string][]*waiter.Waiter{}, bound: bound}
}
