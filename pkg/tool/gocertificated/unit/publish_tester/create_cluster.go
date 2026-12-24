package publish_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
)

func (o *Tester) CreateCluster() {
	o.t.Helper()
	domain := []string{
		constant.FixtureDomain,
		constant.FixtureInternalDomain,
		constant.FixtureLocalDomain,
	}
	address := []string{constant.FixtureAddress}
	_, e := o.Service.CreateAuthority(
		o.t.Context(),
		&server.AuthorityBody{
			Name:             constant.FixtureClusterAuthority,
			Kind:             server.AuthorityKind(constant.KindIntermediate),
			CommonName:       constant.FixtureIssuingCommonName,
			PermittedDomain:  &domain,
			PermittedAddress: &address,
		},
	)
	assert.NoError(o.t, e)
}
