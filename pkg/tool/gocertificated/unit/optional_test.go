package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"go.uber.org/goleak"
	"io"
	"net/http"
	"testing"
)

func TestDaemonWithoutForgePublishesNothing(t *testing.T) {
	s := base.New(t).DropForge()
	c := s.GeneratedClient()
	server_tester.New(t).PostAuthority(c, server_tester.RootBody())
	server_tester.New(t).PostAuthority(c, server_tester.ClusterBody())
	issued := server_tester.New(t).PostCertificate(c)
	assert.Integer(t, http.StatusOK, issued.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
	pending, e := c.GetPublicationWithResponse(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, http.StatusInternalServerError, pending.StatusCode())
	assert.StringContains(t, "not configured", string(pending.Body))
	published, f := c.PostPublicationWithResponse(t.Context())
	assert.NoError(t, f)
	assert.Integer(t, http.StatusInternalServerError, published.StatusCode())
	assert.StringContains(t, "not configured", string(published.Body))
	assert.StringContains(
		t,
		"not configured",
		s.Tools().MustCallToolError(constant.Publish, map[string]any{}),
	)
	assert.Count(t, 0, s.Forge.Commits())
}

func TestPageWithoutForgeSilentOnPublication(t *testing.T) {
	s := base.New(t).DropForge()
	s.CreateRoot()

	for _, path := range []string{
		constant.DashboardPath,
		constant.AuthoritiesPath,
	} {
		page := s.Page(path)
		assert.StringContains(t, "Example Root CA", page)
		assert.StringNotContains(t, "Published", page)
		assert.StringNotContains(t, "publi", page)
		assert.StringNotContains(t, "pending", page)
	}

	assert.Count(t, 0, s.Reporter.Events())
}

func TestPageWithForgeCountsPublication(t *testing.T) {
	s := base.New(t)
	s.CreateRoot()
	page := s.Page(constant.DashboardPath)
	assert.StringContains(t, "2 pending publication", page)
	assert.StringContains(t, "Published", page)
	assert.StringContains(t, "Commit 2 files", page)
}

func TestDaemonWithoutForgeLeavesNothingRunning(t *testing.T) {
	s := base.New(t).DropForge()
	before := goleak.IgnoreCurrent()
	d := s.Daemon()
	workers := d.Workers()
	assert.Count(t, 1, workers)

	for _, w := range workers {
		w.Start(t.Context())
	}

	for _, w := range workers {
		w.Close()
	}

	d.Close()
	goleak.VerifyNone(t, before)
}

func TestDaemonWithoutLoginServesRootAndNoPage(t *testing.T) {
	s := base.New(t).DropForge().DropLogin()
	root := authority_tester.Armor(authority_tester.NewRoot())
	created := server_tester.New(t).PostRoot(s.GeneratedClient(), root)
	assert.Integer(t, http.StatusOK, created.StatusCode())
	read := func(path string) (int, string) {
		r, e := s.Served().Client().Get(s.Served().Address(path))
		assert.NoError(t, e)
		defer errors.PanicClose(r.Body)
		b, f := io.ReadAll(r.Body)
		assert.NoError(t, f)

		return r.StatusCode, string(b)
	}
	status, body := read(constant.RootPath)
	assert.Integer(t, http.StatusOK, status)
	assert.String(t, root, body)

	for _, path := range []string{
		constant.DashboardPath,
		constant.AuthoritiesPath,
		constant.CreateAuthorityPath,
	} {
		absent, _ := read(path)
		assert.Integer(t, http.StatusNotFound, absent)
	}
}
