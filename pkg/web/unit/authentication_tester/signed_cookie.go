package authentication_tester

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"net/http"
	"time"
)

func (o *Tester) SignedCookie(ago time.Duration) *http.Cookie {
	o.t.Helper()
	u := signed_user.New("golf", "", "", "", time.Now().Add(time.Hour))
	u.AuthenticationTime = time.Now().Add(-ago)

	return o.Party.Cookie(u)
}
