package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/gitlab/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestMergeSendsReviewedSha(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"iid":3,"project_id":7,"state":"merged"}`),
	)
	v, e := client_tester.Connect(t, s.URL).MergeMergeRequest(
		t.Context(),
		7,
		3,
		"abc123",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "merged", v.State)
	assert.String(t, http.MethodPut, s.Last().Method)
	assert.String(
		t,
		"/api/v4/projects/7/merge_requests/3/merge",
		s.Last().URL.Path,
	)
	assert.String(t, `{"sha":"abc123"}`, s.LastBody())
}

func TestMergeRefusalIsConflict(t *testing.T) {
	for _, status := range []int{
		http.StatusMethodNotAllowed,
		http.StatusNotAcceptable,
		http.StatusConflict,
	} {
		s := upstream_server.New(
			t,
			upstream_server.WithStatus(status),
			upstream_server.WithAnswer(`{"message":"refused"}`),
		)
		_, e := client_tester.Connect(t, s.URL).MergeMergeRequest(
			t.Context(),
			7,
			3,
			"abc123",
		)
		assert.True(t, conflict.Is(e))
	}
}

func TestMergeWithoutShaSendsNothing(t *testing.T) {
	s := upstream_server.New(t)
	_, e := client_tester.Connect(t, s.URL).MergeMergeRequest(
		t.Context(),
		7,
		3,
		"",
	)
	assert.True(t, validation.Is(e))
	assert.Integer(t, 0, s.Count())
}
