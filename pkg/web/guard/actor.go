package guard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/guard/principal_key"
	"github.com/funtimecoding/soil/pkg/web/guard/subject_key"
)

func Actor(
	x context.Context,
	declared string,
) *actor.Actor {
	if subject, _ := x.Value(subject_key.Key{}).(string); subject != "" {
		return actor.NewUser(subject)
	}

	if c := callsign(x); c != "" {
		return actor.NewSession(c)
	}

	if p, _ := x.Value(principal_key.Key{}).(*actor.Actor); p != nil {
		return p
	}

	return actor.NewDeclared(declared)
}
