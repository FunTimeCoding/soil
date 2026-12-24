package proxmox_series

import "github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"

func NewStorage() *Storage {
	result := &Storage{
		Status: description(
			"proxmox_storage_status",
			"Storage status, one series per observed status with value 1",
			appendStatus(constant.StorageLabels),
		),
		Used: description(
			"proxmox_storage_used_bytes",
			"Storage space used in bytes",
			constant.StorageLabels,
		),
		Total: description(
			"proxmox_storage_total_bytes",
			"Storage size in bytes",
			constant.StorageLabels,
		),
		Shared: description(
			"proxmox_storage_shared",
			"Whether the storage is shared among cluster nodes",
			constant.StorageLabels,
		),
	}

	return result
}
