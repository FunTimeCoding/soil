package served_chain

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"net"
	"strconv"
	"time"
)

func Read(
	x context.Context,
	host string,
	port int,
	serverName string,
	upgrade string,
	timeout time.Duration,
) ([]*x509.Certificate, error) {
	d := net.Dialer{Timeout: timeout}
	c, e := d.DialContext(x, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(c)

	if f := c.SetDeadline(time.Now().Add(timeout)); f != nil {
		return nil, f
	}

	switch upgrade {
	case "":
	case constant.UpgradeMail:
		if g := upgradeMail(c); g != nil {
			return nil, g
		}
	case constant.UpgradeDatabase:
		if g := upgradeDatabase(c); g != nil {
			return nil, g
		}
	default:
		return nil, validation.New(constant.UpgradeUnknown, upgrade)
	}

	t := tls.Client(
		c,
		&tls.Config{ServerName: serverName, InsecureSkipVerify: true},
	)

	if h := t.HandshakeContext(x); h != nil {
		return nil, h
	}

	return t.ConnectionState().PeerCertificates, nil
}
