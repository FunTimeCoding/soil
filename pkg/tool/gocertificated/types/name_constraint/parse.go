package name_constraint

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"net"
)

func Parse(
	domain []string,
	address []string,
) (*Constraint, error) {
	if len(domain) == 0 {
		return nil, validation.New("an authority names its permitted domains")
	}

	result := New()
	result.PermittedDomain = domain

	for _, a := range address {
		_, network, e := net.ParseCIDR(a)

		if e != nil {
			return nil, validation.New(
				"permitted address is not a network: %s",
				a,
			)
		}

		result.PermittedAddress = append(result.PermittedAddress, network)
	}

	return result, nil
}
