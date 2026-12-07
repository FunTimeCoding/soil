package guard

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"net/http"
)

func Actor(
	q *http.Request,
	declared string,
) *actor.Actor {
	if subject := Subject(q); subject != "" {
		return actor.NewUser(subject)
	}

	if p := Principal(q); p != nil {
		return p
	}

	return actor.NewDeclared(declared)
}
