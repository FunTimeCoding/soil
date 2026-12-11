package convert

import (
	"crypto/sha256"
	"crypto/x509"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"strings"
)

func fingerprint(c *x509.Certificate) string {
	sum := sha256.Sum256(c.Raw)
	var octets []string

	for _, b := range sum {
		octets = append(octets, fmt.Sprintf(constant.FingerprintFormat, b))
	}

	return strings.Join(octets, constant.FingerprintJoin)
}
