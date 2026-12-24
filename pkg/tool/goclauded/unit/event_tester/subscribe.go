package event_tester

import "github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"

func (o *Tester) Subscribe(s *base.Server) (<-chan Event, func()) {
	o.t.Helper()

	return o.SubscribeQuery(s, "subscribe=roster,activity,summary")
}
