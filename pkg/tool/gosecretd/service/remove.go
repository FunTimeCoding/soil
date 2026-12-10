package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"maps"
	"slices"
)

func (s *Service) Remove(
	x context.Context,
	path string,
	key string,
) ([]string, error) {
	if e := validatePath(path); e != nil {
		return nil, e
	}

	if key == "" {
		return nil, validation.New("key is required")
	}

	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) ([]string, error) {
			result, e := s.client.Read(y, path)

			if e != nil {
				return nil, e
			}

			if _, okay := result[key]; !okay {
				return nil, not_found.New(constant.KeyKind, key)
			}

			delete(result, key)

			if f := s.client.Put(y, path, result); f != nil {
				return nil, f
			}

			return slices.Sorted(maps.Keys(result)), nil
		},
	)
}
