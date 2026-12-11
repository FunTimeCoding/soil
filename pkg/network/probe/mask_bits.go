//go:build darwin

package probe

import (
	"golang.org/x/net/route"
	"math/bits"
)

func maskBits(a route.Addr) int {
	var mask []byte

	switch v := a.(type) {
	case *route.Inet4Addr:
		mask = v.IP[:]
	case *route.Inet6Addr:
		mask = v.IP[:]
	default:
		return 0
	}

	result := 0

	for _, b := range mask {
		result += bits.OnesCount8(b)
	}

	return result
}
