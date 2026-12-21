package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/signed_in_user"
)

func (c *Client) AccountName(x context.Context) (string, error) {
	r, e := c.client.SignedInUser.GetSignedInUserWithParams(
		signed_in_user.NewGetSignedInUserParamsWithContext(x),
	)

	if e != nil {
		return "", refusal.Classify(e)
	}

	if r.Payload == nil {
		return "", unexpected.Format("grafana named no authenticated account")
	}

	return r.Payload.Name, nil
}
