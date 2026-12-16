package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

func Dependency(v *dependency.Dependency) *server.Dependency {
	result := &server.Dependency{
		Job:     v.Job,
		Peer:    v.Peer,
		Host:    v.Host,
		Resting: v.Resting,
		Seen:    v.SeenAt,
	}

	if v.PlaceName != "" {
		result.PlaceKind = &v.PlaceKind
		result.PlaceIdentifier = &v.PlaceIdentifier
		result.PlaceName = &v.PlaceName
	}

	return result
}
