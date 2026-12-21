package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/unit/stream_tester"
	"net/http"
	"testing"
)

func TestStreamFollowsEveryClaimChange(t *testing.T) {
	s := base.New(t)
	r := stream_tester.New(t).Open(s.Served())
	assert.String(t, "[]", stream_tester.New(t).ReadEvent(r))
	c := s.GeneratedClient()
	claimed, e := c.PutClaimWithResponse(
		context.Background(),
		client.PutClaimJSONRequestBody{
			Item:  "jira-ABC-1",
			Owner: "alfa@host.example",
		},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusOK, claimed.StatusCode())
	assert.StringContains(
		t,
		`"item":"jira-ABC-1","owner":"alfa@host.example"`,
		stream_tester.New(t).ReadEvent(r),
	)
	released, f := c.DeleteClaimWithResponse(
		context.Background(),
		&client.DeleteClaimParams{
			Item:  "jira-ABC-1",
			Owner: "alfa@host.example",
		},
	)
	assert.NoError(t, f)
	assert.Integer(t, http.StatusNoContent, released.StatusCode())
	assert.String(t, "[]", stream_tester.New(t).ReadEvent(r))
}
