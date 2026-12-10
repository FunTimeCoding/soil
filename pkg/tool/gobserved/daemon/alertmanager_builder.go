package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/alertmanager_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

func alertmanagerBuilder(
	o *option.Observe,
	l *logger.Logger,
	r face.Reporter,
) func(*instance.Instance) (*alertmanager_peered.Peered, error) {
	return func(i *instance.Instance) (*alertmanager_peered.Peered, error) {
		a, e := o.Alertmanager(i)

		if e != nil {
			return nil, e
		}

		return alertmanager_peered.New(
			a,
			peer.New(
				join.Colon(constant.AlertmanagerPeer, i.Name),
				i.Alertmanager.Host,
				a,
				l,
				r,
			),
		), nil
	}
}
