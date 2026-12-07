package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/system"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/option"
	"net/http"
	"net/http/httptest"
)

func (o *Tester) DaemonActor(
	daemon string,
	token string,
) (int, string) {
	o.t.Helper()
	w := option.New("", "foxtrot")
	w.Issuer = o.server.Issuer()
	_, l := system.ClaimPort()
	s := server.New(
		identity.New(daemon, "", ""),
		w,
		memory.New(),
		func(g *guard.Mux) {
			g.Token(
				"/actor",
				func(
					r http.ResponseWriter,
					q *http.Request,
				) {
					a := guard.Actor(q, "")
					_, e := r.Write([]byte(join.Space(a.Kind, a.Identifier)))
					errors.PanicOnError(e)
				},
			)
		},
	).WithListener(l)
	s.Start()
	o.t.Cleanup(s.Close)
	q := httptest.NewRequest(http.MethodGet, "/actor", nil)
	q.Header.Set(
		webConstant.Authorization,
		key_value.Space(webConstant.Bearer, token),
	)
	r := httptest.NewRecorder()
	s.Mux.ServeHTTP(r, q)

	return r.Code, r.Body.String()
}
