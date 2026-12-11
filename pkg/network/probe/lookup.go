package probe

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"net"
)

func lookup(
	x context.Context,
	r *net.Resolver,
	kind string,
	name string,
) ([]string, error) {
	switch kind {
	case constant.KindAddress, constant.KindAddressSix:
		family := "ip4"

		if kind == constant.KindAddressSix {
			family = "ip6"
		}

		addresses, e := r.LookupNetIP(x, family, name)

		return addressText(addresses, e)
	case constant.KindCanonical:
		c, e := r.LookupCNAME(x, name)

		return []string{c}, e
	case constant.KindText:
		return r.LookupTXT(x, name)
	case constant.KindMail:
		records, e := r.LookupMX(x, name)
		var result []string

		for _, m := range records {
			result = append(result, fmt.Sprintf("%d %s", m.Pref, m.Host))
		}

		return result, e
	case constant.KindNameServer:
		records, e := r.LookupNS(x, name)
		var result []string

		for _, n := range records {
			result = append(result, n.Host)
		}

		return result, e
	case constant.KindService:
		_, records, e := r.LookupSRV(x, "", "", name)
		var result []string

		for _, s := range records {
			result = append(
				result,
				fmt.Sprintf(
					"%d %d %d %s",
					s.Priority,
					s.Weight,
					s.Port,
					s.Target,
				),
			)
		}

		return result, e
	default:
		return r.LookupAddr(x, name)
	}
}
