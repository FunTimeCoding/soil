package guard

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"net/http"
)

type Mux struct {
	mux      *http.ServeMux
	tokens   []string
	session  func(http.HandlerFunc) http.HandlerFunc
	signedIn func(func(*signed_user.User) error)
}
