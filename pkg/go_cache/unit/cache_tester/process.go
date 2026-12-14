package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/system/types/process_entry"
	"time"
)

func (t *Tester) Process(
	name string,
	age time.Duration,
) {
	t.Processes.Add(process_entry.New(1, 0, name, t.Clock.Now().Add(-age)))
}
