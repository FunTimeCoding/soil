package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"net/url"
)

func (s *Server) Generate(names ...string) (int, string) {
	s.t.Helper()
	v := s.Served()
	r, e := v.Requester(s.t).Exchange(
		v.Target(constant.GeneratePath).
			WithMethod(http.MethodPost).
			WithBody(
				webConstant.FormEncoded,
				[]byte(url.Values{constant.FileNameField: names}.Encode()),
			).
			WithContext(s.t.Context()).
			StopAtRedirect(),
	)
	assert.FatalOnError(s.t, e)
	defer errors.LogClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.FatalOnError(s.t, f)

	return r.StatusCode, string(b)
}
