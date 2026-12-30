package server_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
)

func RequestBody() *server.AuthorityRequestBody {
	return &server.AuthorityRequestBody{
		Name: constant.FixtureClusterAuthority,
		Request: new(
			authority_tester.NewSigningRequest(
				constant.FixtureIssuingCommonName,
			),
		),
		PermittedDomain: []string{constant.FixtureDomain},
	}
}
