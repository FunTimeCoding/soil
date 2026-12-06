package service_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
)

func Sample() *entry.Entry {
	v := entry.Stub()
	v.Action = "restart"
	v.Actor = *actor.NewSession("alice")

	return v
}
