package proxmox_series

import "slices"

func appendLabel(
	label []string,
	extra ...string,
) []string {
	return slices.Concat(label, extra)
}
