package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/external/dump_program"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"time"
)

func New() *Postgres {
	return &Postgres{
		Authorization: client.NewEnvironment,
		Client:        BuildClient,
		Dump:          dump_program.New(),
		Clock:         time.Now,
	}
}
