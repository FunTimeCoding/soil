package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/presence"
)

func Presence(v *presence.Presence) *server.Presence {
	return &server.Presence{
		PlaceKind:       v.PlaceKind,
		PlaceIdentifier: v.PlaceIdentifier,
		PlaceName:       v.PlaceName,
		State:           v.State,
		Since:           v.Since,
		Seen:            v.SeenAt,
	}
}
