package guard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
)

func (g *Mux) WithAuthenticated(register func(func(context.Context, *signed_user.User) error)) *Mux {
	g.authenticated = register

	return g
}
