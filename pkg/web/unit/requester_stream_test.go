package unit

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unreadable_body"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/file_download"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/unit/failing_writer"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestStreamWritesBody(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("alfa"))
	var b bytes.Buffer
	n, e := requester_tester.New(t, s.URL).Stream(
		t.Context(),
		request.Get("/items"),
		&b,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", b.String())
	assert.Integer(t, 4, int(n))
}

func TestStreamBrokenBodyIsUnreadable(t *testing.T) {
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
	t.Cleanup(s.Close)
	var b bytes.Buffer
	_, e := requester_tester.New(t, s.URL).Stream(
		t.Context(),
		request.Get("/items"),
		&b,
	)
	assert.True(t, unreadable_body.Is(e))
}

func TestStreamWriterFailureIsNotBody(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("alfa"))
	failure := failing_writer.BrokenPipe()
	_, e := requester_tester.New(t, s.URL).Stream(
		t.Context(),
		request.Get("/items"),
		failing_writer.New(failure),
	)
	assert.False(t, unreadable_body.Is(e))
	assert.ErrorIs(t, e, failure)
}

func TestSaveFailedWriteLeavesNoFile(t *testing.T) {
	base := t.TempDir()
	failure := failing_writer.BrokenPipe()
	_, e := file_download.Save(
		base,
		"bravo",
		func(io.Writer) (int64, error) {
			return 0, failure
		},
	)
	assert.ErrorIs(t, e, failure)
	assert.Count(t, 0, system.ReadDirectory(base))
}

func TestSaveFailedRenameLeavesNoPart(t *testing.T) {
	base := t.TempDir()
	system.MakeDirectory(filepath.Join(base, "bravo", "charlie"))
	_, e := file_download.Save(
		base,
		"bravo",
		func(w io.Writer) (int64, error) {
			n, f := w.Write([]byte("alfa"))

			return int64(n), f
		},
	)
	assert.Error(t, e)
	assert.Count(t, 1, system.ReadDirectory(base))
}
