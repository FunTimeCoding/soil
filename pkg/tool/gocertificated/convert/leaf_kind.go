package convert

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
)

func LeafKind(usage []x509.ExtKeyUsage) []server.LeafKind {
	var result []server.LeafKind

	for _, u := range usage {
		for k, v := range constant.LeafUsage {
			if v == u {
				result = append(result, server.LeafKind(k))
			}
		}
	}

	return result
}
