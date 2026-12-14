package flow_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/result"
	"github.com/google/uuid"
	"net/http"
	"net/url"
)

func (o *Tester) ResumeAs(
	clientIdentifier string,
	redirectLocator string,
	authenticationCookie *http.Cookie,
	scope string,
	extra url.Values,
) *result.Authorize {
	o.t.Helper()
	verifier := fmt.Sprintf("%s%s", uuid.New(), uuid.New())
	state := uuid.New().String()
	r := o.Exchange(
		o.authorizeRequest(
			clientIdentifier,
			redirectLocator,
			scope,
			state,
			computeCodeChallenge(verifier),
		).WithParameters(extra).WithCookie(authenticationCookie),
	)
	errors.PanicClose(r.Body)

	return result.NewAuthorize(
		o.code(r, state),
		verifier,
		redirectLocator,
		authenticationCookie,
	)
}
