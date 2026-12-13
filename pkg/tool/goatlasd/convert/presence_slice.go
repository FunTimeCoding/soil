package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/presence"
)

func PresenceSlice(v []*presence.Presence) []server.Presence {
	result := []server.Presence{}

	for _, e := range v {
		result = append(result, *Presence(e))
	}

	return result
}
