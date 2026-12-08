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
		context.Background(),
		s.guard,
		func(context.Context) ([]string, error) {
			result, e := s.client.Read(path)

			if e != nil {
				return nil, e
			}

			if _, okay := result[key]; !okay {
				return nil, not_found.New(constant.KeyKind, key)
			}

			delete(result, key)

			if f := s.client.Put(path, result); f != nil {
				return nil, f
			}

			return slices.Sorted(maps.Keys(result)), nil
		},
	)
}
