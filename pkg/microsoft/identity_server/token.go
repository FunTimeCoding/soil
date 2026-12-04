package identity_server

import (
	"github.com/funtimecoding/soil/pkg/microsoft/constant"
	"github.com/google/uuid"
	"net/http"
	"slices"
	"strings"
	"time"
)

func (s *Server) token(
	w http.ResponseWriter,
	r *http.Request,
) {
	if e := r.ParseForm(); e != nil {
		http.Error(w, e.Error(), http.StatusBadRequest)

		return
	}

	client, secret, okay := r.BasicAuth()

	if !okay {
		client = r.PostForm.Get("client_id")
		secret = r.PostForm.Get("client_secret")
	}

	s.lock.Lock()
	defer s.lock.Unlock()
	registration, known := s.registrations[client]

	if !known || registration.Secret != secret {
		refuse(
			w,
			http.StatusUnauthorized,
			constant.InvalidClient,
			constant.InvalidClientSecretCode,
			"Invalid client secret provided.",
		)

		return
	}

	g, found := s.grants[r.PostForm.Get("code")]

	switch {
	case !found || g.client != client ||
		g.redirect != r.PostForm.Get("redirect_uri"):
		refuse(
			w,
			http.StatusBadRequest,
			constant.ExpiredGrant,
			constant.UnknownGrantCode,
			"The provided authorization code is invalid.",
		)

		return
	case g.redeemed:
		refuse(
			w,
			http.StatusBadRequest,
			constant.ExpiredGrant,
			constant.RedeemedGrantCode,
			"The provided value for the code parameter has already been redeemed.",
		)

		return
	case time.Since(g.issued) > s.codeLifetime:
		refuse(
			w,
			http.StatusBadRequest,
			constant.ExpiredGrant,
			constant.ExpiredGrantCode,
			"The provided authorization code has expired.",
		)

		return
	case g.challenge != "" &&
		challenge(r.PostForm.Get("code_verifier")) != g.challenge:
		refuse(
			w,
			http.StatusBadRequest,
			constant.ExpiredGrant,
			constant.VerifierMismatchCode,
			"The Code_Verifier does not match the code_challenge supplied in the authorization request.",
		)

		return
	}

	g.redeemed = true
	result := map[string]any{
		"token_type":     "Bearer",
		"scope":          g.scope,
		"expires_in":     int(constant.TokenLifetime.Seconds()),
		"ext_expires_in": int(constant.TokenLifetime.Seconds()),
		"access_token":   uuid.New().String(),
		"id_token":       s.identifierToken(g),
	}

	if slices.Contains(strings.Fields(g.scope), "offline_access") {
		result["refresh_token"] = uuid.New().String()
	}

	answer(w, http.StatusOK, result)
}
