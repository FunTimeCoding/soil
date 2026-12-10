package alertmanager_peered

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
)

func New(
	a face.AlertmanagerClient,
	alertmanagerGuard *peer.Guard,
) *Peered {
	return &Peered{alertmanager: a, alertmanagerGuard: alertmanagerGuard}
}
