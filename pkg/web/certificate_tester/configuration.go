package certificate_tester

import "crypto/tls"

func (c *Certificate) Configuration() *tls.Config {
	return &tls.Config{Certificates: []tls.Certificate{c.pair}}
}
