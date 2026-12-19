package collector_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"time"
)

func NewLease(
	address string,
	hostname string,
	p *host.Host,
) *lease.Lease {
	return lease.New(
		constant.SourceLease,
		constant.FixtureHardwareAddress,
		address,
		hostname,
		false,
		p,
		time.Now(),
	)
}
