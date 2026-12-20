package service

import (
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/board_entry"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/instance"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/note_writer"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_entry"
)

func New(
	p *pool.Pool[instance.Instance, *instance.Instance, *instance_client.Client[face.GitLabClient]],
	i *instance.Inventory,
) *Service {
	return &Service{
		inventory: i,
		pool:      p,
		notifier:  notifier.New(),
		entries:   make(map[string][]*board_entry.Entry),
		requests:  make(map[string][]*request_entry.Entry),
		writers:   note_writer.New(),
	}
}
