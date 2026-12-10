package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"maps"
	"slices"
)

func (s *Service) Merge(
	x context.Context,
	path string,
	values map[string]string,
) ([]string, error) {
	if e := validatePath(path); e != nil {
		return nil, e
	}

	if len(values) == 0 {
		return nil, validation.New("values are required")
	}

	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) ([]string, error) {
			result, e := s.client.Read(y, path)

			if not_found.Is(e) {
				result = map[string]string{}
			} else if e != nil {
				return nil, e
			}

			maps.Copy(result, values)

			if f := s.client.Put(y, path, result); f != nil {
				return nil, f
			}

			return slices.Sorted(maps.Keys(result)), nil
		},
	)
}
