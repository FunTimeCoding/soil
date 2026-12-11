package probe

import "net/netip"

func addressText(
	addresses []netip.Addr,
	e error,
) ([]string, error) {
	var result []string

	for _, a := range addresses {
		result = append(result, a.String())
	}

	return result, e
}
