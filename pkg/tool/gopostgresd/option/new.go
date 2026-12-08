package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/dump"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"time"
)

func New() *Postgres {
	return &Postgres{
		Authorization: client.NewEnvironment,
		Client:        BuildClient,
		Dump:          dump.New(),
		Clock:         time.Now,
	}
}
