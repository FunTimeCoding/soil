package service

import (
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/board_entry"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/gitlab_instance"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_entry"
	"time"
)

func New(
	p *pool.Pool[gitlab_instance.Instance, *gitlab_instance.Instance, *instance_client.Client[face.GitLabClient]],
	i *gitlab_instance.Inventory,
	staleAge time.Duration,
	page string,
) *Service {
	return &Service{
		inventory: i,
		pool:      p,
		notifier:  notifier.New(),
		entries:   make(map[string][]*board_entry.Entry),
		requests:  make(map[string][]*request_entry.Entry),
		open:      make(map[string][]*request_entry.Entry),
		staleAge:  staleAge,
		concernTracker: concern_tracker.New(
			time.Now,
			page,
			concern_tracker.WithKind(
				constant.StaleRequest,
				staleAge,
				i.Names()...),
		),
	}
}
