package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/gitlab/project"
	"github.com/funtimecoding/soil/pkg/gitlab/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"gitlab.com/gitlab-org/api/client-go/v3"
	"net/http"
	"testing"
)

func TestMissingFileIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNotFound),
		upstream_server.WithAnswer(`{"message":"404 File Not Found"}`),
	)
	_, e := client_tester.Connect(t, s.URL).File(
		t.Context(),
		7,
		"main",
		"alfa/bravo.go",
	)
	assert.True(t, not_found.Is(e))
	assert.String(t, "main", s.Last().URL.Query().Get("ref"))
}

func TestMissingFileDoesNotExist(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNotFound),
		upstream_server.WithAnswer(`{"message":"404 File Not Found"}`),
	)
	exists, e := client_tester.Connect(t, s.URL).FileExists(
		t.Context(),
		project.New(
			&gitlab.Project{ID: 7, Namespace: &gitlab.ProjectNamespace{}},
		),
		"main",
		"alfa/bravo.go",
	)
	assert.NoError(t, e)
	assert.False(t, exists)
}
