package service

import "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"

func kindText(v []constant.CertificateKind) []string {
	var result []string

	for _, k := range v {
		result = append(result, string(k))
	}

	return result
}
