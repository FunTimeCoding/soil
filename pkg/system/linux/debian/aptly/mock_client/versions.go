package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) Versions(
	x context.Context,
	repository string,
	name string,
) ([]string, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	if c.fail != nil {
		return nil, c.fail
	}

	return c.versions[join.Slash([]string{repository, name})], nil
}
