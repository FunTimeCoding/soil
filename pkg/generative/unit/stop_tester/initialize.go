package stop_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (s *Tester) Initialize() string {
	s.t.Helper()
	r, e := s.served.Requester(s.t).Exchange(
		s.t.Context(),
		s.served.Target(webConstant.ModelContextPath).
			WithMethod(http.MethodPost).
			WithBody(webConstant.Object, []byte(constant.InitializeRequest)).
			WithHeader(
				webConstant.AcceptHeader,
				join.CommaSpace(
					[]string{webConstant.Object, webConstant.EventStream},
				),
			),
	)
	assert.FatalOnError(s.t, e)
	errors.PanicClose(r.Body)

	return r.Header.Get(webConstant.SessionIdentifierHeader)
}
