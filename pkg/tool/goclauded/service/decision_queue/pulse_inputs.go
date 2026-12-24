package decision_queue

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) PulseInputs(x context.Context) []error {
	callsigns, e := s.store.UnpulsedCallsigns(x)

	if e != nil {
		return []error{e}
	}

	var result []error

	for _, c := range callsigns {
		r, holder, f := s.reading(x, c)

		if f != nil {
			result = append(result, f)

			continue
		}

		if r.Action(s.clock()) != constant.BatchSend {
			continue
		}

		if g := s.pulse(
			x,
			holder.Identifier,
			fmt.Sprintf(constant.BatchPulseFormat, r.Unpulsed),
		); g != nil {
			result = append(result, g)

			continue
		}

		if h := s.store.MarkInputsPulsed(x, c, r.NewestInputTime); h != nil {
			result = append(result, h)
		}
	}

	return result
}
