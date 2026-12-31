package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/external/repository_publisher"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/option"
)

func (d *Daemon) addForge(
	o *option.Certificate,
	l *logger.Logger,
	r face.Reporter,
) {
	d.forge = o.Forge()
	d.forgeGuard = peer.New(constant.ForgePeer, "", d.forge, l, r)
	d.service.WithPublisher(
		repository_publisher.New(
			d.forge,
			o.Project,
			o.Branch,
			o.AuthorityDirectory,
			o.SecretAuthority,
			o.SecretPath,
		),
		d.forgeGuard,
	)
}
