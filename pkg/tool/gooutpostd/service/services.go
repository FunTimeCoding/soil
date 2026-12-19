package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/types/service"
)

func (s *Service) Services(x context.Context, origin string) ([]*service.Service, error) {
	all, e := s.reader.Services(x)

	if e != nil {
		return nil, e
	}

	var result []*service.Service

	for _, v := range all {
		if origin != "" && v.Origin != origin {
			continue
		}

		result = append(result, v)
	}

	return result, nil
}
