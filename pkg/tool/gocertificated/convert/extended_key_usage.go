package convert

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
)

func extendedKeyUsage(v []x509.ExtKeyUsage) []string {
	var result []string

	for _, u := range v {
		if name, okay := constant.ExtendedKeyUsageName[u]; okay {
			result = append(result, name)
		}
	}

	return result
}
