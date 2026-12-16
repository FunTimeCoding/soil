package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unreadable_body"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/file_download"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestFileDownloadWritesBody(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("alfa"))
	base := t.TempDir()
	assert.FatalOnError(t, file_download.New(s.URL).Write(base, "bravo"))
	assert.String(t, "alfa", system.MustReadFile(base, "bravo"))
	assert.Count(t, 1, system.ReadDirectory(base))
}

func TestFileDownloadCreatesDirectories(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("alfa"))
	base := filepath.Join(t.TempDir(), "charlie")
	name := filepath.Join("delta", "bravo")
	assert.FatalOnError(t, file_download.New(s.URL).Write(base, name))
	assert.String(t, "alfa", system.MustReadFile(base, name))
}

func TestFileDownloadSendsHeader(t *testing.T) {
	s := upstream_server.New(t)
	assert.FatalOnError(
		t,
		file_download.New(s.URL).
			WithHeader("X-Alfa", "bravo").
			Write(t.TempDir(), "charlie"),
	)
	assert.String(t, "bravo", s.Last().Header.Get("X-Alfa"))
}

func TestFileDownloadNotFoundLeavesNoFile(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithStatus(http.StatusNotFound))
	base := t.TempDir()
	assert.True(t, not_found.Is(file_download.New(s.URL).Write(base, "bravo")))
	assert.Count(t, 0, system.ReadDirectory(base))
}

func TestFileDownloadBrokenBodyLeavesNoFile(t *testing.T) {
	s := httptest.NewServer(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				w.Header().Set("Content-Length", "100")
				_, e := w.Write([]byte("alfa"))
				errors.PanicOnError(e)
			},
		),
	)
	defer s.Close()
	base := t.TempDir()
	assert.True(
		t,
		unreadable_body.Is(file_download.New(s.URL).Write(base, "bravo")),
	)
	assert.Count(t, 0, system.ReadDirectory(base))
}

func TestFileDownloadRefusesEscapingName(t *testing.T) {
	s := upstream_server.New(t)
	parent := t.TempDir()
	assert.Error(
		t,
		file_download.New(s.URL).Write(
			filepath.Join(parent, "base"),
			filepath.Join(soil.ParentDirectory, "bravo"),
		),
	)
	assert.False(t, system.FileExists(filepath.Join(parent, "bravo")))
}
