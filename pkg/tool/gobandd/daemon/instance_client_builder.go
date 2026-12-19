package daemon

import (
	bandFace "github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/option"
)

func instanceClientBuilder(
	o *option.Band,
	l *logger.Logger,
	r face.Reporter,
) func(*instance.Instance) (*instance_client.Client[bandFace.BandClient], error) {
	return func(i *instance.Instance) (*instance_client.Client[bandFace.BandClient], error) {
		c, e := o.Engine(i)

		if e != nil {
			return nil, e
		}

		return instance_client.New(
			c,
			peer.New(
				join.Colon(constant.InstancePeer, i.Name),
				i.Host,
				c,
				l,
				r,
			),
		), nil
	}
}
