package hypervisor_observer

import (
	proxmoxConstant "github.com/funtimecoding/soil/pkg/proxmox/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func (o *Observer) Collect(m chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	for _, v := range o.last {
		o.collectScrape(m, v.Hypervisor, v.Failure == nil, v.Duration.Seconds())

		if v.Failure != nil {
			continue
		}

		for _, r := range v.Resources {
			switch r.Type {
			case proxmoxConstant.NodeType:
				o.collectNode(m, v.Hypervisor, r)
			case proxmoxConstant.MachineType, proxmoxConstant.ContainerType:
				o.collectGuest(m, v.Hypervisor, r)
			case proxmoxConstant.StorageType:
				o.collectStorage(m, v.Hypervisor, r)
			}
		}

		for _, n := range v.Nodes {
			if n.Version != nil {
				o.collectVersion(m, v.Hypervisor, n.Name, n.Version)
			}

			if n.UpdatesFailure == nil {
				m <- gauge(
					o.node.UpdatePending,
					float64(len(n.Updates)),
					v.Hypervisor,
					n.Name,
				)
			}
		}

		o.collectBackup(m, v.Hypervisor, v.Unbacked)
	}
}
