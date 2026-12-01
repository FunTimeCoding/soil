package flow_tester

import (
	"fmt"
	"github.com/google/uuid"
	"net/http"
	"net/url"
)

func (o *Tester) ResumeAuthorize(
	clientIdentifier string,
	redirectLocator string,
	authenticationCookie *http.Cookie,
	extra url.Values,
) *http.Response {
	o.t.Helper()
	q := o.authorizeRequest(
		clientIdentifier,
		redirectLocator,
		"openid offline",
		uuid.New().String(),
		computeCodeChallenge(fmt.Sprintf("%s%s", uuid.New(), uuid.New())),
	).WithParameters(extra)

	if authenticationCookie != nil {
		q.WithCookie(authenticationCookie)
	}

	return o.Exchange(q)
}
