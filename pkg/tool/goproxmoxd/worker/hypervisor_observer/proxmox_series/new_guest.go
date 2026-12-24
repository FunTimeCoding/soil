package proxmox_series

import "github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"

func NewGuest() *Guest {
	result := &Guest{
		Status: description(
			"proxmox_guest_status",
			"Guest status, one series per observed status with value 1",
			appendStatus(constant.GuestLabels),
		),
		Template: description(
			"proxmox_guest_template",
			"Whether the guest is a template",
			constant.GuestLabels,
		),
		Tag: description(
			"proxmox_guest_tag",
			"One series per tag assigned to the guest, always 1",
			appendLabel(constant.GuestLabels, constant.TagLabel),
		),
		Processor: description(
			"proxmox_guest_processor_ratio",
			"Guest processor utilization between 0 and 1",
			constant.GuestLabels,
		),
		ProcessorCount: description(
			"proxmox_guest_processor_count",
			"Number of processors assigned to the guest",
			constant.GuestLabels,
		),
		MemoryUsed: description(
			"proxmox_guest_memory_used_bytes",
			"Memory used by the guest in bytes",
			constant.GuestLabels,
		),
		MemoryTotal: description(
			"proxmox_guest_memory_total_bytes",
			"Memory assigned to the guest in bytes",
			constant.GuestLabels,
		),
		DiskUsed: description(
			"proxmox_guest_disk_used_bytes",
			"Root image space used by the guest in bytes",
			constant.GuestLabels,
		),
		DiskTotal: description(
			"proxmox_guest_disk_total_bytes",
			"Root image size of the guest in bytes",
			constant.GuestLabels,
		),
		Uptime: description(
			"proxmox_guest_uptime_seconds",
			"Guest uptime in seconds",
			constant.GuestLabels,
		),
		NetworkReceive: description(
			"proxmox_guest_network_receive_bytes",
			"Bytes received by the guest since it was started",
			constant.GuestLabels,
		),
		NetworkTransmit: description(
			"proxmox_guest_network_transmit_bytes",
			"Bytes sent by the guest since it was started",
			constant.GuestLabels,
		),
		DiskRead: description(
			"proxmox_guest_disk_read_bytes",
			"Bytes read from block devices since the guest was started",
			constant.GuestLabels,
		),
		DiskWritten: description(
			"proxmox_guest_disk_written_bytes",
			"Bytes written to block devices since the guest was started",
			constant.GuestLabels,
		),
	}

	return result
}
