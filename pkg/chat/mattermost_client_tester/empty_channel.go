package mattermost_client_tester

import (
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/mattermost/mattermost/server/public/model"
	"net/http"
	"net/url"
)

func EmptyChannel(asked *url.Values) func(*http.ServeMux) {
	return func(m *http.ServeMux) {
		m.HandleFunc(
			"/api/v4/channels/alfa/posts",
			func(
				w http.ResponseWriter,
				q *http.Request,
			) {
				*asked = q.URL.Query()
				web.Encode(w, model.NewPostList())
			},
		)
	}
}
