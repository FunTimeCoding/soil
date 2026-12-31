package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
)

func (o *Tester) AlterRequest(change func(*authority_request.Request)) {
	o.t.Helper()
	m := lite.New(logger.New(o.t.Context()), o.Daemon.LitePath)
	defer relational.CloseMapper(m)
	q := authority_request.Stub()
	assert.NoError(o.t, m.WithContext(o.t.Context()).Take(q).Error)
	change(q)
	assert.NoError(o.t, m.WithContext(o.t.Context()).Save(q).Error)
}
