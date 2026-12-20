package flow_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
	"net/http"
)

func (o *Tester) DaemonActor(
	daemon string,
	a face.Authorizer,
) (int, string) {
	o.t.Helper()
	w := option.New("", "foxtrot")
	w.Issuer = o.server.Issuer()
	w.Trust = o.Roots()
	port, l := system.ClaimPort()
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
					c := guard.Actor(q.Context(), "")
					_, e := r.Write([]byte(join.Space(c.Kind, c.Identifier)))
					errors.PanicOnError(e)
				},
			)
		},
	).WithListener(l)
	s.Start(o.t.Context())
	o.t.Cleanup(s.Close)
	target := fmt.Sprintf("http://%s:%d/actor", webConstant.Loopback, port)
	r := requester.New(locator.NewOrigin(target)).WithAuthorizer(a)
	defer r.Close()
	response, e := r.Exchange(o.t.Context(), request.Absolute(target))
	assert.FatalOnError(o.t, e)
	defer errors.PanicClose(response.Body)
	body, f := io.ReadAll(response.Body)
	assert.FatalOnError(o.t, f)

	return response.StatusCode, string(body)
}
