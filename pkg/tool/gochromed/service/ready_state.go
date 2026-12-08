package service

import (
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/remediable"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
)

func (s *Service) readyState(identifier string) (string, error) {
	var result string
	e := s.source.Page(identifier).WithTimeout(
		constant.TabStateTimeout,
	).Evaluate(browserConstant.ChromiumReadyStateExpression, &result)

	if e == nil {
		return result, nil
	}

	if remediable.Is(e) {
		return constant.TabStateAsleep, nil
	}

	return "", e
}
