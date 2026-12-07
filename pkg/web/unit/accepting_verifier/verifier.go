package accepting_verifier

import "github.com/funtimecoding/soil/pkg/web/authorization/actor"

type Verifier struct {
	token string
	actor *actor.Actor
}
