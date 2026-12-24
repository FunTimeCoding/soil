package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/mark"
)

func (s *Service) CreateMark(
	x context.Context,
	label string,
	note string,
) (*mark.Mark, error) {
	if label == "" {
		return nil, validation.New(constant.LabelRequired)
	}

	result := mark.New(s.clock(), label, note)

	if e := s.store.CreateMark(x, result); e != nil {
		return nil, e
	}

	return result, nil
}
