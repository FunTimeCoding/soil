package guard

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"log"
)

func (g *Mux) Authenticated(hook func(*signed_user.User) error) {
	if g.authenticated == nil {
		log.Panic("guard: authentication hook without WithAuthenticated")
	}

	g.authenticated(hook)
}
