package service

import (
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/event_store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/runner"
)

type Service struct {
	store  *store.Store
	events *event_store.Store
	runner *runner.Runner
}
