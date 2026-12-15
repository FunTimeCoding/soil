package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
)

func (o *Tester) Overview(
	n face.EventNotifier,
	instances ...string,
) *overview.Service {
	o.t.Helper()

	return overview.New(
		o.Service(),
		o.Metric(),
		o.Log(),
		instances,
		instances,
		n,
		o.recorder(),
		o.clock,
	)
}
