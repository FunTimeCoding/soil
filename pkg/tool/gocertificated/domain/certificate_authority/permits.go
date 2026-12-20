package certificate_authority

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"slices"
)

func (a *Authority) Permits(kind constant.CertificateKind) bool {
	u := a.material.Certificate.ExtKeyUsage

	if len(u) == 0 {
		return true
	}

	return slices.Contains(u, constant.LeafUsage[kind])
}
