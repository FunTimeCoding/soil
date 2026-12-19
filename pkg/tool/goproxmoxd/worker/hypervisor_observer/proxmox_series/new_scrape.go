package proxmox_series

import "github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"

func NewScrape() *Scrape {
	return &Scrape{
		Success: description(
			"proxmox_scrape_success",
			"Whether the last poll of the hypervisor succeeded",
			constant.HypervisorLabels,
		),
		Duration: description(
			"proxmox_scrape_duration_seconds",
			"Duration of the last poll of the hypervisor in seconds",
			constant.HypervisorLabels,
		),
	}
}
