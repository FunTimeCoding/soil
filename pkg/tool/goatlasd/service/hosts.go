package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/store/result"

func (s *Service) Hosts() ([]*result.Host, error) {
	return s.store.Hosts()
}
