package internet_address_list

import "net"

func (l List) FirstUnused(n *net.IPNet) net.IP {
	used := make(map[string]bool)

	for _, e := range l {
		used[e.Address.String()] = true
	}

	first := n.IP.Mask(n.Mask)
	increment(first)

	for i := first; n.Contains(i); increment(i) {
		if !used[i.String()] {
			return i
		}
	}

	return nil
}
