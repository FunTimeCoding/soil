package service

import (
	"authelia.com/provider/oauth2"
	"authelia.com/provider/oauth2/compose"
	"authelia.com/provider/oauth2/token/jwt"
	"context"
	"crypto/rsa"
	"github.com/funtimecoding/soil/pkg/tool/gogated/store"
	"github.com/funtimecoding/soil/pkg/tool/gogated/store/provider_storage"
	"time"
)

func provider(
	secret string,
	issuer string,
	s *store.Store,
	signingKey *rsa.PrivateKey,
	keyIdentifier string,
) oauth2.Provider {
	c := &oauth2.Config{
		GlobalSecret:                         []byte(secret),
		AccessTokenLifespan:                  time.Hour,
		RefreshTokenLifespan:                 30 * 24 * time.Hour,
		AuthorizeCodeLifespan:                10 * time.Minute,
		Issuer:                               issuer,
		EnforcePKCE:                          true,
		EnforceJWTProfileAccessTokens:        true,
		JWTProfileAccessTokenDefaultAudience: []string{issuer},
		RedirectSecureChecker:                oauth2.IsRedirectURISecure,
		ScopeStrategy:                        oauth2.WildcardScopeStrategy,
	}
	keyGetter := func(context.Context) (any, error) {
		return signingKey, nil
	}
	signer := &jwt.DefaultStrategy{
		Config: c,
		Issuer: signingIssuer(signingKey, keyIdentifier),
	}

	return compose.Compose(
		c,
		provider_storage.New(s),
		&compose.CommonStrategy{
			CoreStrategy: compose.NewOAuth2JWTStrategy(
				signer,
				compose.NewOAuth2HMACStrategy(c),
				c,
			),
			OpenIDConnectTokenStrategy: compose.NewOpenIDConnectStrategy(
				keyGetter,
				signer,
				c,
			),
			Strategy: signer,
		},
		compose.OAuth2AuthorizeExplicitFactory,
		compose.OAuth2PKCEFactory,
		compose.OAuth2RefreshTokenGrantFactory,
		compose.OAuth2ClientCredentialsGrantFactory,
		compose.OpenIDConnectExplicitFactory,
		compose.OpenIDConnectRefreshFactory,
		compose.OAuth2TokenIntrospectionFactory,
	)
}
