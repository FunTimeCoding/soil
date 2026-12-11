package convert

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
	"time"
)

func Link(
	c *x509.Certificate,
	now time.Time,
) *certificate_check.Link {
	result := certificate_check.NewLink()
	result.Subject = c.Subject.String()
	result.Issuer = c.Issuer.String()
	result.Serial = c.SerialNumber.Text(constant.SerialBase)
	result.NotBefore = c.NotBefore
	result.NotAfter = c.NotAfter
	result.DaysLeft = int(c.NotAfter.Sub(now).Hours() / 24)
	result.Host = host(c)
	result.Fingerprint = fingerprint(c)
	result.Authority = c.IsCA
	result.KeyUsage = keyUsage(c.KeyUsage)
	result.ExtendedKeyUsage = extendedKeyUsage(c.ExtKeyUsage)
	result.PermittedDomain = c.PermittedDNSDomains

	if len(c.PermittedIPRanges) > 0 {
		result.PermittedAddress = address(c.PermittedIPRanges)
	}

	return result
}
