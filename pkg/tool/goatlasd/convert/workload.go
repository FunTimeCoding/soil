package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

func Workload(v *workload.Workload) *server.Workload {
	return &server.Workload{
		Source:         v.Source,
		Kind:           v.Kind,
		Scope:          &v.Scope,
		Name:           v.Name,
		Package:        &v.Package,
		Version:        &v.Version,
		HostKind:       &v.HostKind,
		HostIdentifier: &v.HostIdentifier,
		HostName:       &v.HostName,
		ObserveTime:    v.ObserveTime,
	}
}
