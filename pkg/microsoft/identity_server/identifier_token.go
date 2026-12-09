package identity_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/microsoft/constant"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/google/uuid"
	"slices"
	"strings"
	"time"
)

func (s *Server) identifierToken(g *grant) string {
	now := time.Now()
	scopes := strings.Fields(g.scope)
	claims := map[string]any{
		"iss": s.Issuer(),
		"aud": g.client,
		"iat": now.Unix(),
		"nbf": now.Unix(),
		"exp": now.Add(constant.TokenLifetime).Unix(),
		"sub": pairwise(g.client, s.User.Object),
		"oid": s.User.Object,
		"tid": constant.FixtureTenant,
		"ver": constant.TokenVersion,
		"uti": uuid.New().String(),
	}

	if g.nonce != "" && !s.withoutNonce {
		claims["nonce"] = g.nonce
	}

	if s.authenticated != nil {
		claims["auth_time"] = g.issued.Add(-*s.authenticated).Unix()
	}

	if slices.Contains(scopes, "profile") {
		claims["name"] = s.User.Name
		claims["preferred_username"] = s.User.PreferredUsername
	}

	if slices.Contains(scopes, "email") && s.User.Mail != "" {
		claims["email"] = s.User.Mail
	}

	signer, e := jose.NewSigner(
		jose.SigningKey{
			Algorithm: jose.RS256,
			Key:       jose.JSONWebKey{Key: s.key, KeyID: s.keyIdentifier},
		},
		(&jose.SignerOptions{}).WithType("JWT"),
	)
	errors.PanicOnError(e)
	result, e := jwt.Signed(signer).Claims(claims).Serialize()
	errors.PanicOnError(e)

	return result
}
