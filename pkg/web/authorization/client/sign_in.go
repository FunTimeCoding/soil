package client

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/authorization/client/types/flow_state"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/google/uuid"
	"net/http"
	"net/url"
	"strconv"
)

func (c *Client) SignIn(
	w http.ResponseWriter,
	r *http.Request,
) {
	if e := c.ensureProvider(r.Context()); e != nil {
		c.fail(w, e, constant.ProviderDiscoveryFailed)

		return
	}

	verifier := generateVerifier()
	state := uuid.New().String()
	nonce := uuid.New().String()
	age := maximumAge(r.URL.Query().Get(constant.MaximumAgeParameter))
	b, e := json.Marshal(
		flow_state.New(
			verifier,
			state,
			nonce,
			localPath(r.URL.Query().Get(constant.ReturnParameter)),
			c.callbackLocator,
			age,
		),
	)
	errors.PanicOnError(e)
	encrypted, e := c.encrypt(b)
	errors.PanicOnError(e)
	http.SetCookie(
		w,
		&http.Cookie{
			Name:     constant.AuthorizationFlowCookie,
			Value:    encrypted,
			HttpOnly: true,
			Secure:   c.secure,
			Path:     constant.RootPath,
			SameSite: http.SameSiteLaxMode,
		},
	)
	authorize, e := url.Parse(c.provider.Endpoint().AuthURL)

	if e != nil {
		c.fail(w, e, constant.ProviderDiscoveryFailed)

		return
	}

	q := authorize.Query()
	q.Set("response_type", constant.CodeParameter)
	q.Set(constant.ClientIdentifierParameter, c.identifier)
	q.Set("redirect_uri", c.callbackLocator)
	q.Set(constant.ScopeField, c.scope)
	q.Set("state", state)
	q.Set(constant.NonceParameter, nonce)
	q.Set("code_challenge", computeChallenge(verifier))
	q.Set("code_challenge_method", "S256")

	if age > 0 {
		q.Set(constant.MaximumAgeParameter, strconv.Itoa(age))
	}

	authorize.RawQuery = q.Encode()
	http.Redirect(w, r, authorize.String(), http.StatusFound)
}
