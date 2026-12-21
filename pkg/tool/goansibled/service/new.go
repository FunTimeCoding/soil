package service

import (
	provisionStore "github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/worker/apply_runner"
)

func New(
	s *provisionStore.Store,
	v *store.Store,
	r *apply_runner.Runner,
) *Service {
	return &Service{store: s, events: v, runner: r}
}
