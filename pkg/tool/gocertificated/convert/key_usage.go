package convert

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
)

func keyUsage(u x509.KeyUsage) []string {
	var result []string

	for _, bit := range constant.KeyUsageOrder {
		if u&bit != 0 {
			result = append(result, constant.KeyUsageName[bit])
		}
	}

	return result
}
