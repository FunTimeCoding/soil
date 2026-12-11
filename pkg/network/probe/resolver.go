package probe

import (
	"context"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"net"
)

func resolver(server string) *net.Resolver {
	if server == "" {
		return net.DefaultResolver
	}

	address := server

	if _, _, e := net.SplitHostPort(server); e != nil {
		address = net.JoinHostPort(server, constant.DomainPort)
	}

	return &net.Resolver{
		PreferGo: true,
		Dial: func(
			x context.Context,
			network string,
			_ string,
		) (net.Conn, error) {
			var d net.Dialer

			return d.DialContext(x, network, address)
		},
	}
}
