package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
)

func entryResponses(entries []entry.Entry) []server.EntryResponse {
	result := make([]server.EntryResponse, len(entries))

	for i, e := range entries {
		r := server.EntryResponse{
			Id:         int(e.Identifier),
			Timestamp:  e.Timestamp,
			Action:     e.Action,
			Actor:      e.Actor.Identifier,
			ActorKind:  e.Actor.Kind,
			ActorName:  e.ActorName,
			CreateTime: &e.CreateTime,
		}

		if e.System != "" {
			r.System = &e.System
		}

		if e.Service != "" {
			r.Service = &e.Service
		}

		if e.Description != "" {
			r.Description = &e.Description
		}

		result[i] = r
	}

	return result
}
