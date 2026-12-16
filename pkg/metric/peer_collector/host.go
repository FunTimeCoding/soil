package peer_collector

import (
	"net"
	"net/url"
	"strings"
)

func host(address string) string {
	if address == "" {
		return ""
	}

	if strings.Contains(address, "://") {
		u, e := url.Parse(address)

		if e != nil {
			return ""
		}

		return strings.ToLower(u.Hostname())
	}

	if h, _, e := net.SplitHostPort(address); e == nil {
		return strings.ToLower(h)
	}

	return strings.ToLower(address)
}
