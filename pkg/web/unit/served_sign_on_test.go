package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/route"
	"io"
	"net/http"
	"testing"
)

func TestServedSignOnHandsTestUserToSessionRoute(t *testing.T) {
	s := model_context_server.New(
		t,
		option.New(""),
		model_context_server.WithAuthentication(),
	)
	s.Serve(
		func(g *guard.Mux) {
			g.Session(
				route.Get("/who"),
				func(
					w http.ResponseWriter,
					r *http.Request,
				) {
					_, e := io.WriteString(w, guard.User(r).Name)
					errors.Panic(e)
				},
			)
		},
	)
	r, e := s.UnsignedRequester(t).Exchange(
		t.Context(),
		s.SignedTarget(t, "/who"),
	)
	assert.NoError(t, e)
	defer errors.PanicClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.NoError(t, f)
	assert.Integer(t, http.StatusOK, r.StatusCode)
	assert.String(t, "Kilo Lima", string(b))
}

func TestServedSignInReachesMountedHook(t *testing.T) {
	var signed []*signed_user.User
	s := model_context_server.New(
		t,
		option.New(""),
		model_context_server.WithAuthentication(),
	)
	s.Serve(
		func(g *guard.Mux) {
			g.Authenticated(
				func(_ context.Context, u *signed_user.User) error {
					signed = append(signed, u)

					return nil
				},
			)
			g.Session(
				route.Get("/who"),
				func(
					w http.ResponseWriter,
					r *http.Request,
				) {
					_, e := io.WriteString(w, guard.User(r).Name)
					errors.Panic(e)
				},
			)
		},
	)
	c := s.Authenticate(t)
	assert.Count(t, 1, signed)
	assert.String(t, "Alfa Bravo", signed[0].Name)
	r, e := s.UnsignedRequester(t).Exchange(
		t.Context(),
		s.Target("/who").WithCookie(c),
	)
	assert.NoError(t, e)
	defer errors.PanicClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.NoError(t, f)
	assert.Integer(t, http.StatusOK, r.StatusCode)
	assert.String(t, "Alfa Bravo", string(b))
}
