package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/presence"

func (s *Service) Presences() ([]*presence.Presence, error) {
	return s.store.Presences()
}
