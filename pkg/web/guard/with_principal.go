package guard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/guard/principal_key"
	"net/http"
)

func WithPrincipal(
	q *http.Request,
	a *actor.Actor,
) *http.Request {
	return q.WithContext(context.WithValue(q.Context(), principal_key.Key{}, a))
}
