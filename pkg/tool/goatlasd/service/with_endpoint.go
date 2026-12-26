package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/face"

func (s *Service) WithEndpoint(c ...face.EndpointCollector) *Service {
	s.endpoints = c

	return s
}
