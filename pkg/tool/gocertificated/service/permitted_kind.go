package service

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
)

func permittedKind(v *[]server.LeafKind) ([]constant.CertificateKind, error) {
	if v == nil {
		return nil, nil
	}

	var result []constant.CertificateKind

	for _, k := range *v {
		kind := constant.CertificateKind(k)

		if _, known := constant.LeafUsage[kind]; !known {
			return nil, validation.New("not a leaf kind: %s", kind)
		}

		result = append(result, kind)
	}

	return result, nil
}
