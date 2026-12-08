package option

import (
	"github.com/funtimecoding/soil/pkg/gitlab"
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"time"
)

func New() *Certificate {
	return &Certificate{
		Authorization: client.NewEnvironment,
		Clock:         time.Now,
		Forge:         func() face.GitLabClient { return gitlab.NewEnvironment() },
	}
}
