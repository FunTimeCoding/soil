package guard

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"log"
)

func (g *Mux) SignedIn(hook func(*signed_user.User) error) {
	if g.signedIn == nil {
		log.Panic("guard: sign-in hook without WithSignedIn")
	}

	g.signedIn(hook)
}
