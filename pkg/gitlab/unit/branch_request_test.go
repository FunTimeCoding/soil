package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/gitlab/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestBranchWithoutMergeRequestIsNotFound(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`[]`))
	_, e := client_tester.Connect(t, s.URL).BranchRequest(
		t.Context(),
		7,
		"alfa",
	)
	assert.True(t, not_found.Is(e))
	assert.String(t, "alfa", s.Last().URL.Query().Get("source_branch"))
}

func TestBranchRequestOfMissingProjectIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNotFound),
		upstream_server.WithAnswer(`{"message":"404 Project Not Found"}`),
	)
	_, e := client_tester.Connect(t, s.URL).BranchRequest(
		t.Context(),
		7,
		"alfa",
	)
	assert.True(t, not_found.Is(e))
}

func TestFindBranchRequestWithoutOneFindsNothing(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`[]`))
	r, found, e := client_tester.Connect(t, s.URL).FindBranchRequest(
		t.Context(),
		7,
		"alfa",
	)
	assert.NoError(t, e)
	assert.False(t, found)
	assert.Nil(t, r)
}
