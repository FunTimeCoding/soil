package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
)

func (o *Tester) RegisterRoot(root *certificate_authority.Authority) *service.Service {
	o.t.Helper()
	result := o.Service()
	_, e := result.RegisterRoot(
		o.t.Context(),
		&server.RootBody{Certificate: authority_tester.Armor(root)},
	)
	assert.NoError(o.t, e)

	return result
}
