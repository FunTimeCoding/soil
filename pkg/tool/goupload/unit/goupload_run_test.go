package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goupload"
	"github.com/funtimecoding/soil/pkg/tool/goupload/unit/archive_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"io"
	"net/http"
	"testing"
)

func TestRunPutsArchiveWithHeaders(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithStatus(http.StatusCreated))
	assert.FatalOnError(
		t,
		goupload.Run(
			t.Context(),
			archive_tester.Directory(t),
			s.URL,
			"charlie",
			"v1.0.0",
			map[string]string{"X-Delta": "echo"},
		),
	)
	r := s.Last()
	assert.String(t, http.MethodPut, r.Method)
	assert.String(
		t,
		"/projects/charlie/packages/generic/alfa/v1.0.0/alfa-linux-amd64.zip",
		r.URL.Path,
	)
	assert.String(t, "echo", r.Header.Get("X-Delta"))
	b, e := io.ReadAll(r.Body)
	assert.FatalOnError(t, e)
	assert.String(t, "bravo", string(b))
}

func TestRunRefusesUploadNotCreated(t *testing.T) {
	s := upstream_server.New(t)
	assert.Error(
		t,
		goupload.Run(
			t.Context(),
			archive_tester.Directory(t),
			s.URL,
			"charlie",
			"v1.0.0",
			nil,
		),
	)
}
