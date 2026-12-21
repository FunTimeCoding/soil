package guard

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

func (g *Mux) WithAuthenticated(register func(func(*signed_user.User) error)) *Mux {
	g.authenticated = register

	return g
}
