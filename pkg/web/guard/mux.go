package guard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/face"
	"net/http"
	"time"
)

type Mux struct {
	mux           *http.ServeMux
	tokens        []string
	verifier      face.TokenVerifier
	accounts      []face.TokenVerifier
	session       func(http.HandlerFunc) http.HandlerFunc
	fresh         func(time.Duration, http.HandlerFunc) http.HandlerFunc
	authenticated func(func(context.Context, *signed_user.User) error)
}
