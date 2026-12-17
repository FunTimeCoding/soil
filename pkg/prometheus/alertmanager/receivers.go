package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/refusal"
	"github.com/prometheus/alertmanager/api/v2/client/receiver"
	"github.com/prometheus/alertmanager/api/v2/models"
)

func (c *Client) Receivers(x context.Context) ([]*models.Receiver, error) {
	r, e := c.client.Receiver.GetReceivers(
		receiver.NewGetReceiversParamsWithContext(x),
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return r.GetPayload(), nil
}
