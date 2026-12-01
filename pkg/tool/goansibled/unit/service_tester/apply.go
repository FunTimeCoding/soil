package service_tester

import "github.com/funtimecoding/soil/pkg/provision/model/run"

func (o *Tester) Apply() []*run.Run {
	o.t.Helper()

	return o.trigger(nil)
}
