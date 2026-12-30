package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/option"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/worker/issuer_reconciler"
)

func (d *Daemon) addVault(
	o *option.Certificate,
	l *logger.Logger,
	r face.Reporter,
) {
	d.vault = o.Vault()
	d.vaultGuard = peer.New(
		constant.VaultPeer,
		d.vault.Address(),
		d.vault,
		l,
		r,
	)
	d.service.WithVault(d.vault, d.vaultGuard, o.VaultAuthority)
	d.reconciler = issuer_reconciler.New(
		d.service.ReconcileIssuer,
		constant.GaugeInterval,
		l,
		r,
	)
}
