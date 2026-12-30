package certificate_authority

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/name_constraint"
	"net"
	"slices"
)

func (a *Authority) CheckConstraint(c *name_constraint.Constraint) error {
	root := a.material.Certificate

	if len(root.PermittedDNSDomains) > 0 {
		for _, d := range c.PermittedDomain {
			if !slices.ContainsFunc(
				root.PermittedDNSDomains,
				func(p string) bool { return covers(p, d) },
			) {
				return validation.New(constant.ForeignDomain, d)
			}
		}
	}

	for _, i := range c.PermittedAddress {
		permitted := func(n *net.IPNet) bool { return contains(n, i) }

		if len(root.PermittedIPRanges) > 0 &&
			!slices.ContainsFunc(root.PermittedIPRanges, permitted) {
			return validation.New(constant.ForeignAddress, i)
		}

		if slices.ContainsFunc(root.ExcludedIPRanges, permitted) {
			return validation.New(constant.ForeignAddress, i)
		}
	}

	return nil
}
