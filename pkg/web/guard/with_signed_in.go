package guard

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

func (g *Mux) WithSignedIn(register func(func(*signed_user.User) error)) *Mux {
	g.signedIn = register

	return g
}
