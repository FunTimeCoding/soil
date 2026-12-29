package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/gitlab/commit"
)

func (c *Client) ReadCommit(
	_ context.Context,
	_ int64,
	sha string,
) (*commit.Commit, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if result, okay := c.readCommits[sha]; okay {
		return result, nil
	}

	return nil, not_found.Format("commit %s", sha)
}
