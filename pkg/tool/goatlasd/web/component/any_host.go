package component

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"

func AnyHost(v []*lease.Lease) bool {
	for _, e := range v {
		if e.HostName != "" {
			return true
		}
	}

	return false
}
