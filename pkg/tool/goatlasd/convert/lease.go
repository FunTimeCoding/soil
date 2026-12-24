package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
)

func Lease(v *lease.Lease) *server.Lease {
	return &server.Lease{
		Source:          v.Source,
		HardwareAddress: v.HardwareAddress,
		Address:         v.Address,
		Hostname:        &v.Hostname,
		Reserved:        v.Reserved,
		HostKind:        &v.HostKind,
		HostIdentifier:  &v.HostIdentifier,
		HostName:        &v.HostName,
		ObserveTime:     v.ObserveTime,
	}
}
