package hypervisor_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/sample"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/worker/hypervisor_observer/proxmox_series"
	"sync"
)

type Observer struct {
	refresh func(context.Context) []*sample.Sample
	clock   *operation_clock.Clock
	logger  *logger.Logger
	mutex   sync.Mutex
	last    []*sample.Sample
	node    *proxmox_series.Node
	guest   *proxmox_series.Guest
	storage *proxmox_series.Storage
	backup  *proxmox_series.Backup
	scrape  *proxmox_series.Scrape
}
