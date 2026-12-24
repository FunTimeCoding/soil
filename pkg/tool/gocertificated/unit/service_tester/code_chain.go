package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
)

func (o *Tester) CodeChain() *service.Service {
	o.t.Helper()
	v := o.Chain()
	_, e := v.CreateAuthority(o.t.Context(), server_tester.CodeBody())
	assert.NoError(o.t, e)

	return v
}
