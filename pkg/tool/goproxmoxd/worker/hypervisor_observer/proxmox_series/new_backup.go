package proxmox_series

import "github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"

func NewBackup() *Backup {
	result := &Backup{
		Missing: description(
			"proxmox_guest_backup_missing",
			"Present when the guest is covered by no backup job",
			constant.BackupLabels,
		),
		MissingCount: description(
			"proxmox_backup_missing_count",
			"Number of guests covered by no backup job",
			constant.HypervisorLabels,
		),
	}

	return result
}
