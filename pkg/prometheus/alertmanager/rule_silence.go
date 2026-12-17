package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
)

func (c *Client) RuleSilence(x context.Context, name string) (*silence.Silence, error) {
	v, e := c.Silences(x, false)

	if e != nil {
		return nil, e
	}

	for _, s := range v {
		if s.Rule == name {
			return s, nil
		}
	}

	return nil, not_found.New("silence", name)
}
