package probe

import "net"

func interfaceName(source net.IP) string {
	interfaces, e := net.Interfaces()

	if e != nil {
		return ""
	}

	for _, i := range interfaces {
		addresses, f := i.Addrs()

		if f != nil {
			continue
		}

		for _, a := range addresses {
			if n, okay := a.(*net.IPNet); okay && n.IP.Equal(source) {
				return i.Name
			}
		}
	}

	return ""
}
