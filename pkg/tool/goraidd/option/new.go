package option

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/client"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/face"
	authorization "github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"time"
)

func New() *Raid {
	return &Raid{
		Authorization: authorization.NewEnvironment,
		Clock:         time.Now,
		Parser: func() face.Client {
			return client.NewEnvironment(stall_client.WithLong())
		},
	}
}
