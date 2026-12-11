package convert

import "crypto/x509"

func host(c *x509.Certificate) []string {
	result := append([]string{}, c.DNSNames...)

	for _, a := range c.IPAddresses {
		result = append(result, a.String())
	}

	return result
}
