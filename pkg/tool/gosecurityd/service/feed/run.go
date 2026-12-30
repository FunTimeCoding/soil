package feed

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
)

func (s *Service) Run(x context.Context) []error {
	outcomes, e := s.Probe(x, "")
	s.deferred.Store(e != nil && !classify.Reportable(e))

	if e != nil {
		return []error{e}
	}

	var result []error

	for _, o := range outcomes {
		switch o.Result {
		case constant.ProbeUnanswered:
			s.logger.Plain(constant.ProbeSkipped, o.Host, o.Detail)
		case constant.ProbeUnstored:
			result = append(
				result,
				fmt.Errorf(constant.ProbeFailed, o.Host, o.Failure),
			)
		}
	}

	return result
}
