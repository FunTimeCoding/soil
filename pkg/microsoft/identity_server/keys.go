package identity_server

import (
	"github.com/go-jose/go-jose/v4"
	"net/http"
)

func (s *Server) keys(w http.ResponseWriter) {
	answer(
		w,
		http.StatusOK,
		jose.JSONWebKeySet{
			Keys: []jose.JSONWebKey{
				{
					Key:       &s.key.PublicKey,
					KeyID:     s.keyIdentifier,
					Algorithm: string(jose.RS256),
					Use:       "sig",
				},
			},
		},
	)
}
