package hypervisor_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/sample"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/worker/hypervisor_observer/proxmox_series"
	"time"
)

func New(
	refresh func(context.Context) []*sample.Sample,
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	result := &Observer{
		refresh: refresh,
		logger:  l,
		node:    proxmox_series.NewNode(),
		guest:   proxmox_series.NewGuest(),
		storage: proxmox_series.NewStorage(),
		backup:  proxmox_series.NewBackup(),
		scrape:  proxmox_series.NewScrape(),
	}
	result.clock = operation_clock.New(
		constant.HypervisorPollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
