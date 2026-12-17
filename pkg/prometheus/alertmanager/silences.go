package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/refusal"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	rawSilence "github.com/prometheus/alertmanager/api/v2/client/silence"
)

func (c *Client) Silences(x context.Context, expired bool) ([]*silence.Silence, error) {
	p := rawSilence.NewGetSilencesParamsWithContext(x)
	response, e := c.client.Silence.GetSilences(p)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	var result []*silence.Silence

	for _, s := range silence.NewSlice(response.GetPayload(), c.link) {
		if !expired && s.Expired() {
			continue
		}

		result = append(result, s)
	}

	return silence.Sort(result), nil
}
