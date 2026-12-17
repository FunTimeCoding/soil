package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/refusal"
	"github.com/go-openapi/strfmt"
	"github.com/prometheus/alertmanager/api/v2/client/silence"
)

func (c *Client) DeleteSilence(x context.Context, identifier string) error {
	p := silence.NewDeleteSilenceParamsWithContext(x)
	p.SilenceID = strfmt.UUID(identifier)
	result, e := c.client.Silence.DeleteSilence(p)

	if e != nil {
		return refusal.Classify(e)
	}

	if !result.IsSuccess() {
		return unexpected.Format("unexpected response: %+v", result)
	}

	return nil
}
