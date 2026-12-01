package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/report_page"
	"net/http"
)

func (s *Server) Delete(name string) int {
	s.t.Helper()
	v := s.Served()
	r, e := v.Requester(s.t).Exchange(
		v.RawTarget(join.Empty(report_page.Path(name), constant.DeleteSuffix)).
			WithMethod(http.MethodPost).
			WithContext(s.t.Context()).
			StopAtRedirect(),
	)
	assert.FatalOnError(s.t, e)
	defer errors.LogClose(r.Body)

	return r.StatusCode
}
