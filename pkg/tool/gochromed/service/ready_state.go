package service

import (
	"context"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/remediable"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
)

func (s *Service) readyState(
	x context.Context,
	identifier string,
) (string, error) {
	var result string
	e := s.chromium.Page(identifier).WithTimeout(
		constant.TabStateTimeout,
	).Evaluate(x, browserConstant.ChromiumReadyStateExpression, &result)

	if e == nil {
		return result, nil
	}

	if remediable.Is(e) {
		return constant.TabStateAsleep, nil
	}

	return "", e
}
