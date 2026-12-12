package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/loki_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

func lokiBuilder(
	o *option.Observe,
	l *logger.Logger,
	r face.Reporter,
) func(*instance.Instance) (*loki_peered.Peered, error) {
	return func(i *instance.Instance) (*loki_peered.Peered, error) {
		c, e := o.Loki(i)

		if e != nil {
			return nil, e
		}

		return loki_peered.New(
			c,
			peer.New(
				join.Colon(constant.LokiPeer, i.Name),
				i.Loki.Host,
				c,
				l,
				r,
			),
		), nil
	}
}
