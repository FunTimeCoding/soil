package listener_collector

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
)

type Collector struct {
	kubernetes face.KubernetesClient
	guard      *peer.Guard
	logger     *logger.Logger
}
