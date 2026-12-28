package option

import (
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/client"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/face"
	"time"
)

func New() *Arcdps {
	return &Arcdps{
		Interval: constant.SendInterval,
		Clock:    time.Now,
		Raid:     func() face.Client { return client.NewEnvironment() },
	}
}
