package gitlab

import (
	"github.com/funtimecoding/soil/pkg/gitlab/project"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"gitlab.com/gitlab-org/api/client-go/v3"
	"sync"
)

type Client struct {
	client       *gitlab.Client
	mutex        sync.Mutex
	user         *gitlab.User
	verbose      bool
	autoCleanup  bool
	insecure     bool
	retryMax     *int
	groups       []int64
	projects     []int64
	projectCache map[int64]*project.Project
	pool         *pool.Pool
}
