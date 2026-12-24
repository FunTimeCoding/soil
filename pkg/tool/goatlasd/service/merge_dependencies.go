package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"time"
)

func (s *Service) mergeDependencies(
	x context.Context,
	fresh []*dependency.Dependency,
	now time.Time,
) ([]*dependency.Dependency, error) {
	stored, e := s.store.Dependencies(x)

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
			o.ObserveTime = now

			continue
		}

		d.ObserveTime = now
		known[d.Key()] = d
		stored = append(stored, d)
	}

	return stored, nil
}
