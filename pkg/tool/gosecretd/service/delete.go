package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"maps"
	"slices"
	"strings"
)

func (s *Service) Delete(
	x context.Context,
	path string,
) error {
	if e := validatePath(path); e != nil {
		return e
	}

	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			values, f := s.client.Read(y, path)

			if f != nil {
				return f
			}

			if len(values) > 0 {
				return conflict.Format(
					constant.HoldsKeysFormat,
					path,
					strings.Join(slices.Sorted(maps.Keys(values)), ", "),
				)
			}

			return s.client.Delete(y, path)
		},
	)
}
