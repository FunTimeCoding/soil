package name_constraint

import "net"

func networks(v []*net.IPNet) []string {
	result := make([]string, 0, len(v))

	for _, n := range v {
		result = append(result, n.String())
	}

	return result
}
