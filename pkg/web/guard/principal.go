package guard

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/guard/principal_key"
	"net/http"
)

func Principal(q *http.Request) *actor.Actor {
	a, _ := q.Context().Value(principal_key.Key{}).(*actor.Actor)

	return a
}
