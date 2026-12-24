package lease

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"time"
)

func New(
	source string,
	hardwareAddress string,
	address string,
	hostname string,
	reserved bool,
	p *host.Host,
	observeTime time.Time,
) *Lease {
	return &Lease{
		Source:          source,
		HardwareAddress: hardwareAddress,
		Address:         address,
		Hostname:        hostname,
		Reserved:        reserved,
		Attribution:     *attribution.New(p, observeTime),
	}
}
