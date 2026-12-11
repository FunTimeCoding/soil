//go:build !darwin

package probe

import "net/netip"

func gateway(netip.Addr) (netip.Addr, bool) {
	return netip.Addr{}, false
}
