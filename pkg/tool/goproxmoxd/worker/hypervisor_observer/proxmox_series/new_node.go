package proxmox_series

import "github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"

func NewNode() *Node {
	result := &Node{
		Status: description(
			"proxmox_node_status",
			"Node status, one series per observed status with value 1",
			appendStatus(constant.NodeLabels),
		),
		Processor: description(
			"proxmox_node_processor_ratio",
			"Node processor utilization between 0 and 1",
			constant.NodeLabels,
		),
		ProcessorCount: description(
			"proxmox_node_processor_count",
			"Number of processors available to the node",
			constant.NodeLabels,
		),
		MemoryUsed: description(
			"proxmox_node_memory_used_bytes",
			"Memory used by the node in bytes",
			constant.NodeLabels,
		),
		MemoryTotal: description(
			"proxmox_node_memory_total_bytes",
			"Memory available to the node in bytes",
			constant.NodeLabels,
		),
		DiskUsed: description(
			"proxmox_node_disk_used_bytes",
			"Root filesystem space used by the node in bytes",
			constant.NodeLabels,
		),
		DiskTotal: description(
			"proxmox_node_disk_total_bytes",
			"Root filesystem size of the node in bytes",
			constant.NodeLabels,
		),
		Uptime: description(
			"proxmox_node_uptime_seconds",
			"Node uptime in seconds",
			constant.NodeLabels,
		),
		Version: description(
			"proxmox_node_version_info",
			"Proxmox version of the node, always 1",
			appendLabel(
				constant.NodeLabels,
				constant.ReleaseLabel,
				constant.RepositoryLabel,
				constant.VersionLabel,
			),
		),
		UpdatePending: description(
			"proxmox_node_update_pending",
			"Number of package upgrades pending on the node",
			constant.NodeLabels,
		),
	}

	return result
}
