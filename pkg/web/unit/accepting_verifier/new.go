package accepting_verifier

import "github.com/funtimecoding/soil/pkg/web/authorization/actor"

func New(
	token string,
	a *actor.Actor,
) *Verifier {
	return &Verifier{token: token, actor: a}
}
