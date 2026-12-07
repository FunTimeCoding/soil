package guard

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/face"
	"net/http"
)

type Mux struct {
	mux      *http.ServeMux
	tokens   []string
	verifier face.TokenVerifier
	session  func(http.HandlerFunc) http.HandlerFunc
	signedIn func(func(*signed_user.User) error)
}
