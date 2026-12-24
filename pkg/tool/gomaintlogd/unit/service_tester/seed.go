package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
)

func (o *Tester) seed(
	action string,
	name string,
	system string,
	service string,
) {
	o.t.Helper()
	v := entry.Stub()
	v.Action = action
	v.Actor = *actor.NewSession(name)
	v.System = system
	v.Service = service
	assert.NoError(o.t, o.Service.Add(o.t.Context(), v))
}
