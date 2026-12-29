package mock_client

import (
	"github.com/funtimecoding/soil/pkg/failure"
	"github.com/funtimecoding/soil/pkg/gitlab/commit"
	"github.com/funtimecoding/soil/pkg/gitlab/file"
	"gitlab.com/gitlab-org/api/client-go/v3"
)

func New() *Client {
	result := &Client{
		files:       make(map[string]*file.File),
		readCommits: make(map[string]*commit.Commit),
		traces:      make(map[int64]string),
		approvals:   make(map[[2]int64][]string),
		threads:     make(map[string][]*gitlab.Note),
		resolved:    make(map[string]bool),
	}
	result.failures = failure.New(result.Close)

	return result
}
