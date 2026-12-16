package service

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/constant"
)

func (s *Service) Runs(x context.Context) (map[string]*show.Result, error) {
	result := make(map[string]*show.Result)

	for _, n := range s.unit {
		r, e := s.show(x, n)

		if e != nil {
			return nil, fmt.Errorf("show %s: %w", n, e)
		}

		if !r.Known() {
			return nil, not_found.Format(constant.UnitNotFound, n)
		}

		result[n] = r
	}

	return result, nil
}
