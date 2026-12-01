package service_tester

import (
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/provision/types/host_event"
)

func (o *Tester) TriggerHosts(events []*host_event.Event) []*run.Run {
	o.t.Helper()

	return o.trigger(map[string]any{provisionConstant.DownstreamHosts: events})
}
