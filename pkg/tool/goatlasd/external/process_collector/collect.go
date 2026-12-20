package process_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/generated/client"
	"time"
)

func (c *Collector) Collect(
	q context.Context,
	s *host_index.Index,
) ([]*workload.Workload, error) {
	var processes []client.Process
	e := c.guard.Attempt(
		q,
		func(x context.Context) error {
			var f error
			processes, f = c.process.ListProcesses(x)

			return f
		},
	)

	if e != nil {
		return nil, e
	}

	where, okay := s.Resolve(c.host)

	if !okay {
		return nil, unexpected.Format(constant.HostUnknownFormat, c.host)
	}

	var result []*workload.Workload
	now := time.Now()

	for _, p := range processes {
		if !p.Running {
			continue
		}

		result = append(
			result,
			workload.New(
				constant.SourceProcess,
				constant.KindService,
				"",
				p.Name,
				*where,
				now,
			),
		)
	}

	return result, nil
}
