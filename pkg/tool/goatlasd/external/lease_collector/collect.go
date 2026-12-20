package lease_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/client"
	"time"
)

func (c *Collector) Collect(
	q context.Context,
	s *host_index.Index,
) ([]*lease.Lease, error) {
	var leases []client.Lease
	e := c.guard.Attempt(
		q,
		func(x context.Context) error {
			var f error
			leases, f = c.opnsense.ListLeases(x, "")

			return f
		},
	)

	if e != nil {
		return nil, e
	}

	var result []*lease.Lease
	now := time.Now()

	for _, l := range leases {
		where, _ := s.ResolveHost(l.Address, l.HardwareAddress)
		result = append(
			result,
			lease.New(
				constant.SourceLease,
				l.HardwareAddress,
				l.Address,
				l.Hostname,
				l.Reserved,
				where,
				now,
			),
		)
	}

	return result, nil
}
