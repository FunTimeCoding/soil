package guard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"log"
)

func (g *Mux) Authenticated(hook func(context.Context, *signed_user.User) error) {
	if g.authenticated == nil {
		log.Panic("guard: authentication hook without WithAuthenticated")
	}

	g.authenticated(hook)
}
