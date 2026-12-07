package accepting_verifier

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
)

func (v *Verifier) Verify(
	_ context.Context,
	token string,
) (*actor.Actor, error) {
	if token != v.token {
		return nil, fmt.Errorf("token %q is not accepted", token)
	}

	return v.actor, nil
}
