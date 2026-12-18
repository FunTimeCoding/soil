package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/generative/unit/closing_daemon"
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/option"
	"net/http"
	"testing"
)

func TestModelContextServerMountedOnceServed(t *testing.T) {
	s := model_context_server.New(t, option.New(""))
	assert.False(t, s.Mounted())
	s.Serve(func(*guard.Mux) {})
	assert.True(t, s.Mounted())
}

func TestModelContextServerSecondServePanics(t *testing.T) {
	s := model_context_server.New(t, option.New(""))
	s.Serve(func(*guard.Mux) {})
	assert.PanicContains(
		t,
		"served twice",
		func() { s.Serve(func(*guard.Mux) {}) },
	)
}

func TestModelContextServerSecureAnswersOverVerifiedConnection(t *testing.T) {
	s := model_context_server.New(
		t,
		option.New(""),
		model_context_server.WithSecure(certificate_tester.New(t)),
	)
	s.Serve(func(*guard.Mux) {})
	assert.Prefix(t, "https://", s.Address(webConstant.VersionPath))
	r, e := s.UnsignedRequester(t).Exchange(
		t.Context(),
		s.Target(webConstant.VersionPath),
	)
	assert.FatalOnError(t, e)
	errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusOK, r.StatusCode)
}

func TestModelContextServerPlainByDefault(t *testing.T) {
	s := model_context_server.New(t, option.New(""))
	s.Serve(func(*guard.Mux) {})
	assert.Prefix(t, "http://", s.Address(webConstant.VersionPath))
}

func TestModelContextServerClosesMountedDaemonAfterItself(t *testing.T) {
	s := model_context_server.New(t, option.New(""))
	d := closing_daemon.New(func() int { return s.Port })
	s.Mount(d)
	s.Close()
	assert.True(t, d.Closed)
	assert.False(t, d.Answering)
}
