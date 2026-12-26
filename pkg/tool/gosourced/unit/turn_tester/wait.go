package turn_tester

import (
	"github.com/funtimecoding/soil/pkg/time/wait_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/turn_scheduler"
	"time"
)

func (o *Tester) Wait(
	s *turn_scheduler.Scheduler,
	count int,
) {
	o.t.Helper()
	wait_tester.Await(
		o.t,
		func() bool { return s.Waiting() >= count },
		5*time.Second,
	)
}
