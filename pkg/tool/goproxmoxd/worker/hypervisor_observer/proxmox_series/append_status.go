package proxmox_series

import "github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"

func appendStatus(label []string) []string {
	return appendLabel(label, constant.StatusLabel)
}
