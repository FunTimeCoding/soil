package mock_client

import (
	"github.com/funtimecoding/soil/pkg/gitlab/commit"
	"gitlab.com/gitlab-org/api/client-go/v3"
	"time"
)

func (c *Client) SeedCommit(
	sha string,
	created time.Time,
) {
	c.readCommits[sha] = commit.New(
		&gitlab.Commit{ID: sha, CreatedAt: &created},
	)
}
