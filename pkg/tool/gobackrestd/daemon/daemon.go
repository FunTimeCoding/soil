package daemon

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/service"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/worker/backup_observer"
)

type Daemon struct {
	guard    *peer.Guard
	service  *service.Service
	observer *backup_observer.Observer
}
