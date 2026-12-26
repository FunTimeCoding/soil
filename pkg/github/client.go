package github

import (
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"github.com/google/go-github/v94/github"
)

type Client struct {
	client      *github.Client
	pool        *pool.Pool
	autoCleanup bool
}
