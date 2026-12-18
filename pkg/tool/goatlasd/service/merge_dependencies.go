package service

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"time"
)

func (s *Service) mergeDependencies(
	fresh []*dependency.Dependency,
	now time.Time,
) ([]*dependency.Dependency, error) {
	stored, e := s.store.Dependencies()

	if e != nil {
		return nil, e
	}

	known := map[[2]string]*dependency.Dependency{}

	for _, d := range stored {
		known[d.Key()] = d
	}

	for _, d := range fresh {
		if o, okay := known[d.Key()]; okay {
			o.Target = d.Target
			o.SeenAt = now

			continue
		}

		d.SeenAt = now
		known[d.Key()] = d
		stored = append(stored, d)
	}

	return stored, nil
}
