package service

import (
	"github.com/funtimecoding/soil/pkg/band/face"
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/band_instance"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
)

type Service struct {
	pool        *pool.Pool[band_instance.Instance, *band_instance.Instance, *instance_client.Client[face.BandClient]]
	netbox      netbox.Client
	netboxGuard *peer.Guard
	logger      *logger.Logger
	reporter    soilFace.Reporter
}
