package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/dump"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

func New() *Postgres {
	return &Postgres{
		Web:    option.Web{Authorization: client.NewEnvironment},
		Client: BuildClient,
		Dump:   dump.New(),
		Clock:  time.Now,
	}
}
