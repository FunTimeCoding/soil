package mattermost_server

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/mattermost/mattermost/server/public/model"
	"net/http"
)

func ChannelHeader(m *http.ServeMux) {
	m.HandleFunc(
		"GET /api/v4/channels/alfa",
		func(
			w http.ResponseWriter,
			_ *http.Request,
		) {
			web.Encode(
				w,
				&model.Channel{Id: "alfa", Name: "alfa", Header: "bravo"},
			)
		},
	)
	m.HandleFunc(
		"PUT /api/v4/channels/alfa/patch",
		func(
			w http.ResponseWriter,
			q *http.Request,
		) {
			var patch map[string]any
			errors.Panic(json.NewDecoder(q.Body).Decode(&patch))
			header, _ := patch["header"].(string)
			changed := 0

			for _, v := range patch {
				if v != nil {
					changed++
				}
			}

			if changed != 1 {
				header = "patched more than the header"
			}

			web.Encode(
				w,
				&model.Channel{Id: "alfa", Name: "alfa", Header: header},
			)
		},
	)
}
