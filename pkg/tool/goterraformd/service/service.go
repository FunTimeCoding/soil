package service

import (
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/apply_runner"
)

type Service struct {
	store  *store.Store
	runner *apply_runner.Runner
}
