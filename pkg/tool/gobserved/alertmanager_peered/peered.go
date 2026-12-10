package alertmanager_peered

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
)

type Peered struct {
	alertmanager      face.AlertmanagerClient
	alertmanagerGuard *peer.Guard
}
