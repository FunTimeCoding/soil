package service

import (
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/apply_runner"
)

func New(
	s *store.Store,
	r *apply_runner.Runner,
) *Service {
	return &Service{store: s, runner: r}
}
