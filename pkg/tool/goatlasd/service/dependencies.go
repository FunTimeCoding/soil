package service

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
)

func (s *Service) Dependencies(
	f *dependency_filter.Filter,
) ([]*dependency.Dependency, error) {
	v, e := s.store.Dependencies()
	c := f.Criteria()

	if e != nil || c.Host == nil {
		return v, e
	}

	result := []*dependency.Dependency{}

	for _, d := range v {
		if d.HostName == *c.Host {
			result = append(result, d)
		}
	}

	return result, nil
}
