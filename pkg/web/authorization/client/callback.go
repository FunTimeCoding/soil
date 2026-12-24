package client

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/authorization/client/types/flow_state"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"time"
)

func (c *Client) Callback(
	w http.ResponseWriter,
	r *http.Request,
) {
	cookie, e := r.Cookie(constant.AuthorizationFlowCookie)

	if e != nil {
		http.Error(w, "missing flow state", http.StatusBadRequest)

		return
	}

	b, e := c.decrypt(cookie.Value)

	if e != nil {
		http.Error(w, "invalid flow state", http.StatusBadRequest)

		return
	}

	var flow flow_state.State
	errors.Panic(json.Unmarshal(b, &flow))
	state := r.URL.Query().Get("state")

	if state != flow.State {
		http.Error(w, "state mismatch", http.StatusBadRequest)

		return
	}

	code := r.URL.Query().Get(constant.CodeParameter)

	if code == "" {
		http.Error(w, "missing authorization code", http.StatusBadRequest)

		return
	}

	if e = c.ensureProvider(r.Context()); e != nil {
		c.fail(w, e, constant.ProviderDiscoveryFailed)

		return
	}

	tokens, e := c.exchangeCode(
		r.Context(),
		code,
		flow.Verifier,
		flow.CallbackLocator,
	)

	if e != nil {
		c.fail(w, e, constant.TokenExchangeFailed)

		return
	}

	identifierToken := tokens.IdentifierToken

	if identifierToken == "" {
		http.Error(
			w,
			"missing identifier token",
			http.StatusInternalServerError,
		)

		return
	}

	verified, e := c.verifier.Verify(r.Context(), identifierToken)

	if e != nil {
		http.Error(w, "token verification failed", http.StatusUnauthorized)

		return
	}

	if verified.Nonce != flow.Nonce {
		http.Error(w, "nonce mismatch", http.StatusUnauthorized)

		return
	}

	now := time.Now()
	u, e := signedUser(verified, now)

	if e != nil {
		http.Error(w, "unreadable identifier token", http.StatusUnauthorized)

		return
	}

	if flow.MaximumAge > 0 && !u.Fresh(
		time.Duration(flow.MaximumAge)*time.Second+constant.FreshAuthenticationSkew,
		now,
	) {
		http.Error(w, constant.AuthenticationNotRecent, http.StatusUnauthorized)

		return
	}

	if c.authenticated != nil {
		if f := c.authenticated(r.Context(), u); f != nil {
			c.refuseAuthentication(w, f)

			return
		}
	}

	http.SetCookie(w, c.UserCookie(u))
	http.SetCookie(
		w,
		&http.Cookie{
			Name:   constant.AuthorizationFlowCookie,
			MaxAge: -1,
			Path:   constant.RootPath,
			Secure: c.secure,
		},
	)
	http.Redirect(w, r, localPath(flow.ReturnPath), http.StatusFound)
}
