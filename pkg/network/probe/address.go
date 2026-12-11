package probe

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"net"
	"net/netip"
)

func (p *Probe) address(
	x context.Context,
	host string,
) (netip.Addr, error) {
	if a, e := netip.ParseAddr(host); e == nil {
		return a, nil
	}

	bounded, cancel := context.WithTimeout(x, p.timeout)
	defer cancel()
	addresses, e := net.DefaultResolver.LookupNetIP(
		bounded,
		constant.AnyNetwork,
		host,
	)

	if e != nil {
		return netip.Addr{}, e
	}

	for _, a := range addresses {
		if a.Is4() {
			return a, nil
		}
	}

	if len(addresses) == 0 {
		return netip.Addr{}, not_found.Format(constant.AddressMissing, host)
	}

	return addresses[0], nil
}
