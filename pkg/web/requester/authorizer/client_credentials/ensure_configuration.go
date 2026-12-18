package client_credentials

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"golang.org/x/oauth2/clientcredentials"
	"net/url"
)

func (a *Authorizer) ensureConfiguration(x context.Context) error {
	if a.configuration != nil {
		return nil
	}

	p, e := oidc.NewProvider(x, a.issuer)

	if e != nil {
		return e
	}

	a.configuration = &clientcredentials.Config{
		ClientID:       a.client,
		ClientSecret:   a.secret,
		TokenURL:       p.Endpoint().TokenURL,
		EndpointParams: url.Values{constant.AudienceParameter: {a.audience}},
	}

	return nil
}
