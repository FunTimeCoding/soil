package service_tester

import (
	"crypto/tls"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
)

func (o *Tester) Served() (*service.Service, tls.Certificate) {
	o.t.Helper()
	v := o.Chain()
	r, key, e := v.IssueCertificate(
		o.t.Context(),
		server_tester.LeafBody(
			constant.FixtureCommonName,
			[]string{constant.FixtureLocalHost},
		),
	)
	assert.NoError(o.t, e)
	cluster, f := v.Authority(o.t.Context(), constant.FixtureClusterAuthority)
	assert.NoError(o.t, f)
	pair, g := tls.X509KeyPair(
		[]byte(join.Empty(r.Certificate, cluster.Certificate)),
		[]byte(key),
	)
	assert.NoError(o.t, g)

	return v, pair
}
