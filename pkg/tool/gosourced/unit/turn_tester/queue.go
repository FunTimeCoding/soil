package turn_tester

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/turn_scheduler"

func (o *Tester) Queue(
	s *turn_scheduler.Scheduler,
	session string,
	name string,
	granted chan<- string,
) {
	o.t.Helper()
	queued := s.Waiting()
	go func() {
		g, e := s.Take(o.t.Context(), session)

		if e != nil {
			granted <- e.Error()

			return
		}

		granted <- name
		g.Release()
	}()
	o.Wait(s, queued+1)
}
