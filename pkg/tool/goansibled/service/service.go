package service

import (
	provisionStore "github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/worker/apply_runner"
)

type Service struct {
	store  *provisionStore.Store
	events *store.Store
	runner *apply_runner.Runner
}
