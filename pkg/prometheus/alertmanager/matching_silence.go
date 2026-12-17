package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/prometheus/alertmanager/api/v2/models"
	"slices"
)

func (c *Client) matchingSilence(
	x context.Context,
	want models.Matchers,
) (*silence.Silence, error) {
	v, e := c.Silences(x, false)

	if e != nil {
		return nil, e
	}

	key := matcherSet(want)

	for _, s := range v {
		if s.Raw != nil && slices.Equal(matcherSet(s.Raw.Matchers), key) {
			return s, nil
		}
	}

	return nil, nil
}
