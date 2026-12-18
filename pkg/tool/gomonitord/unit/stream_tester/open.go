package stream_tester

import (
	"bufio"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	"net/http"
)

func (o *Tester) Open(s *model_context_server.Server) *bufio.Reader {
	o.t.Helper()
	r, e := s.Requester(o.t).Exchange(
		o.t.Context(),
		s.Target(constant.StreamPath),
	)
	assert.FatalOnError(o.t, e)
	o.t.Cleanup(func() { errors.PanicClose(r.Body) })
	assert.Integer(o.t, http.StatusOK, r.StatusCode)

	return bufio.NewReader(r.Body)
}
