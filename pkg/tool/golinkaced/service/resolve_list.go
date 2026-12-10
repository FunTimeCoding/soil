package service

import (
	"context"
	"strconv"
)

func (s *Service) ResolveList(
	x context.Context,
	value string,
) (int, error) {
	if value == "" {
		return 0, nil
	}

	identifier, e := strconv.Atoi(value)

	if e == nil {
		return identifier, nil
	}

	l, f := s.List(x, value)

	if f != nil {
		return 0, f
	}

	return l.Identifier, nil
}
