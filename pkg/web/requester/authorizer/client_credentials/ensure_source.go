package client_credentials

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
	"net/url"
)

func (a *Authorizer) ensureSource() (oauth2.TokenSource, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if a.source != nil {
		return a.source, nil
	}

	x := oidc.ClientContext(context.Background(), a.pool.Client())

	if a.configuration == nil {
		p, e := oidc.NewProvider(x, a.issuer)

		if e != nil {
			return nil, e
		}

		a.configuration = &clientcredentials.Config{
			ClientID:       a.client,
			ClientSecret:   a.secret,
			TokenURL:       p.Endpoint().TokenURL,
			EndpointParams: url.Values{constant.AudienceParameter: {a.audience}},
		}
	}

	a.source = a.configuration.TokenSource(x)

	return a.source, nil
}
