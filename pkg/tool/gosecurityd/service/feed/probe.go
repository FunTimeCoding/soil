package feed

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/peer"
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/probe_outcome"
)

func (s *Service) Probe(
	x context.Context,
	host string,
) ([]*probe_outcome.Outcome, error) {
	run, e := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (client.HostCommandRun, error) {
			return s.ansible.PostHostCommand(
				y,
				constant.ProbeHostCommand,
				host,
				constant.ProbeSource,
			)
		},
	)

	if e != nil {
		return nil, e
	}

	var result []*probe_outcome.Outcome

	for _, h := range run.Hosts {
		if h.Status != provisionConstant.StoreStatusSuccess {
			o := probe_outcome.New(h.Host, constant.ProbeUnanswered)
			o.Detail = fmt.Sprintf(constant.ProbeAnswered, h.Status, h.Stderr)
			result = append(result, o)

			continue
		}

		if f := s.store(context.WithoutCancel(x), h.Host, h.Stdout); f != nil {
			o := probe_outcome.New(h.Host, constant.ProbeUnstored)
			o.Detail = f.Error()
			o.Failure = f
			result = append(result, o)

			continue
		}

		o := probe_outcome.New(h.Host, constant.ProbeStored)

		if d, g := s.system.Detail(x, h.Host); g == nil {
			o.Summary = d.Summary
		}

		result = append(result, o)
	}

	return result, nil
}
