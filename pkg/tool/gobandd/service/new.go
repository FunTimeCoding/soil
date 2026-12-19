package service

import (
	bandFace "github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/inventory/instance"
)

func New(
	p *pool.Pool[instance.Instance, *instance.Instance, *instance_client.Client[bandFace.BandClient]],
	l *logger.Logger,
	r face.Reporter,
) *Service {
	return &Service{pool: p, logger: l, reporter: r}
}
