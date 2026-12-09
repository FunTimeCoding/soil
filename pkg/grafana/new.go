package grafana

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/go-openapi/strfmt"
	"github.com/grafana/grafana-openapi-client-go/client"
	"net/url"
)

func New(
	l *locator.Locator,
	token string,
) *Client {
	u, e := url.Parse(l.String())
	errors.PanicOnError(e)

	return &Client{
		client: client.NewHTTPClientWithConfig(
			strfmt.Default,
			&client.TransportConfig{
				Host:     u.Host,
				BasePath: constant.BasePath,
				Schemes:  []string{u.Scheme},
				APIKey:   token,
			},
		),
	}
}
