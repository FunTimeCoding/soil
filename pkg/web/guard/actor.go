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

	return actor.NewDeclared(declared)
}
