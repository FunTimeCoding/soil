package identity_server

import (
	"github.com/funtimecoding/soil/pkg/microsoft/constant"
	"net/http"
)

func (s *Server) discovery(w http.ResponseWriter) {
	s.lock.Lock()
	s.discoveries++
	refusing := s.refusing
	s.lock.Unlock()

	if refusing {
		w.WriteHeader(http.StatusServiceUnavailable)

		return
	}

	answer(
		w,
		http.StatusOK,
		map[string]any{
			"issuer":                 s.Issuer(),
			"authorization_endpoint": s.address(constant.AuthorizePath),
			"token_endpoint":         s.address(constant.TokenPath),
			"jwks_uri":               s.address(constant.KeysPath),
			"end_session_endpoint":   s.address(constant.LogoutPath),
			"userinfo_endpoint":      constant.UserLocator,
			"response_types_supported": []string{
				"code",
				"id_token",
				"code id_token",
				"id_token token",
			},
			"response_modes_supported": []string{
				"query",
				"fragment",
				"form_post",
			},
			"scopes_supported": []string{
				"openid",
				"profile",
				"email",
				"offline_access",
			},
			"subject_types_supported":               []string{"pairwise"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
			"token_endpoint_auth_methods_supported": []string{
				"client_secret_post",
				"private_key_jwt",
				"client_secret_basic",
			},
			"claims_supported": []string{
				"sub",
				"iss",
				"aud",
				"exp",
				"iat",
				"nbf",
				"nonce",
				"name",
				"preferred_username",
				"email",
				"oid",
				"tid",
				"ver",
			},
		},
	)
}
