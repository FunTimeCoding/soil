package server_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
)

func VaultBody() *server.AuthorityRequestBody {
	return &server.AuthorityRequestBody{
		Name:            constant.FixtureClusterAuthority,
		CommonName:      new(constant.FixtureIssuingCommonName),
		PermittedDomain: []string{constant.FixtureDomain},
	}
}
