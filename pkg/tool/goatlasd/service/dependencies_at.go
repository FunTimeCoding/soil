package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"

func (s *Service) DependenciesAt(place string) ([]*dependency.Dependency, error) {
	v, e := s.store.Dependencies()

	if e != nil || place == "" {
		return v, e
	}

	result := []*dependency.Dependency{}

	for _, d := range v {
		if d.PlaceName == place {
			result = append(result, d)
		}
	}

	return result, nil
}
