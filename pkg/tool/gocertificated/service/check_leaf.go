package service

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
)

func checkLeaf(
	a *authority.Authority,
	name string,
	kind constant.CertificateKind,
	host []string,
) error {
	if _, known := constant.LeafUsage[kind]; !known {
		return validation.New("not a leaf kind: %s", kind)
	}

	if !a.Permits(kind) {
		return validation.New(
			"authority %s does not issue %s certificates",
			name,
			kind,
		)
	}

	if kind == constant.KindCodeSigning && len(host) > 0 {
		return validation.New("a code-signing certificate names no host")
	}

	return nil
}
