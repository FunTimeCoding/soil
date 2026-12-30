package name_constraint

import (
	"crypto/x509"
	"slices"
)

func (c *Constraint) Matches(v *x509.Certificate) bool {
	expected := &x509.Certificate{}
	c.Apply(expected)

	return v.PermittedDNSDomainsCritical &&
		slices.Equal(v.PermittedDNSDomains, expected.PermittedDNSDomains) &&
		slices.Equal(v.ExcludedDNSDomains, expected.ExcludedDNSDomains) &&
		slices.Equal(
			networks(v.PermittedIPRanges),
			networks(expected.PermittedIPRanges),
		) &&
		slices.Equal(
			networks(v.ExcludedIPRanges),
			networks(expected.ExcludedIPRanges),
		) &&
		slices.Equal(
			v.PermittedEmailAddresses,
			expected.PermittedEmailAddresses,
		) &&
		slices.Equal(
			v.ExcludedEmailAddresses,
			expected.ExcludedEmailAddresses,
		) &&
		slices.Equal(v.PermittedURIDomains, expected.PermittedURIDomains) &&
		slices.Equal(v.ExcludedURIDomains, expected.ExcludedURIDomains)
}
