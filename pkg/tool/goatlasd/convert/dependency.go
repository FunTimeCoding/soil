package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

func Dependency(v *dependency.Dependency) *server.Dependency {
	result := &server.Dependency{
		Job:     v.Job,
		Peer:    v.Peer,
		Target:  v.Target,
		Resting: v.Resting,
		Seen:    v.SeenAt,
	}

	if v.HostName != "" {
		result.HostKind = &v.HostKind
		result.HostIdentifier = &v.HostIdentifier
		result.HostName = &v.HostName
	}

	return result
}
