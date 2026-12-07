package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
)

type TokenVerifier interface {
	Verify(x context.Context, token string) (*actor.Actor, error)
}
