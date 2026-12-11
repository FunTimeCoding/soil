package endpoint_server

import (
	"crypto/tls"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"net"
)

func (s *Server) serve(c net.Conn) {
	defer errors.LogClose(c)
	upgraded := true

	switch s.upgrade {
	case constant.UpgradeMail:
		upgraded = s.upgradeMail(c)
	case constant.UpgradeDatabase:
		upgraded = s.upgradeDatabase(c)
	}

	if !upgraded {
		return
	}

	t := tls.Server(
		c,
		&tls.Config{Certificates: []tls.Certificate{s.certificate}},
	)
	errors.LogOnError(t.Handshake())
}
