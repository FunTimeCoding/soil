package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/system/unit/aptly_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackagesReadsList(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`["Pamd64 charlie 1.2.3 abc"]`),
	)
	result, e := aptly_tester.New(t, s.URL).Packages(t.Context(), "delta")
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"Pamd64 charlie 1.2.3 abc"}, result)
	r := s.Last()
	assert.String(t, "/api/repos/delta/packages", r.URL.Path)
	user, password, okay := r.BasicAuth()
	assert.True(t, okay)
	assert.String(t, "alfa", user)
	assert.String(t, "bravo", password)
}

func TestRefusedPackagesIsErrorNotPanic(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusUnauthorized),
		upstream_server.WithAnswer(`{"error":"authorization required"}`),
	)
	_, e := aptly_tester.New(t, s.URL).Packages(t.Context(), "delta")
	assert.True(t, unexpected.Is(e))
	assert.StringContains(t, "authorization required", e.Error())
}

func TestUploadSendsMultipart(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`["echo.deb"]`))
	path := filepath.Join(t.TempDir(), "echo.deb")
	assert.FatalOnError(t, os.WriteFile(path, []byte("foxtrot"), 0o600))
	assert.FatalOnError(
		t,
		aptly_tester.New(t, s.URL).Upload(t.Context(), "golf", path),
	)
	r := s.Last()
	assert.String(t, "/api/files/golf", r.URL.Path)
	assert.True(
		t,
		strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data"),
	)
}

func TestMissingUploadFileIsError(t *testing.T) {
	s := upstream_server.New(t)
	e := aptly_tester.New(t, s.URL).Upload(
		t.Context(),
		"golf",
		"/nonexistent/hotel.deb",
	)
	assert.Error(t, e)
}
