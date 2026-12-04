package mock_client

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"strings"
)

func (c *Client) resolve(revision string) (string, error) {
	for _, hash := range c.order {
		if revision != "" &&
			strings.HasPrefix(hash, revision) &&
			c.commits[hash].local {
			return hash, nil
		}
	}

	return "", not_found.New(constant.CommitKind, revision)
}
