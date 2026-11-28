package server_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
)

func CodeBody() *server.AuthorityBody {
	domain := []string{constant.FixtureCodeDomain}
	kind := []server.LeafKind{server.LeafKindCodeSigning}

	return &server.AuthorityBody{
		Name:            constant.FixtureCodeAuthority,
		Kind:            server.AuthorityKind(constant.KindIntermediate),
		CommonName:      constant.FixtureCodeCommonName,
		PermittedDomain: &domain,
		PermittedKind:   &kind,
	}
}
