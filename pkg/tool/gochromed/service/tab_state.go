package service

import (
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/state"
)

func (s *Service) tabState(t *tab.Tab) (*state.State, error) {
	ready, e := s.readyState(t.Identifier)

	if e != nil {
		return nil, e
	}

	return state.New(t, ready), nil
}
