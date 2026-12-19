package internet_address_list

import "net"

func (l List) FilterSubnet(n *net.IPNet) List {
	var result List

	for _, e := range l {
		if n.Contains(e.Address) {
			result = append(result, e)
		}
	}

	return result
}
