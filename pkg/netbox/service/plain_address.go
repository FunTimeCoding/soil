package service

import "net"

func plainAddress(v string) string {
	address, _, e := net.ParseCIDR(v)

	if e != nil {
		return v
	}

	return address.String()
}
