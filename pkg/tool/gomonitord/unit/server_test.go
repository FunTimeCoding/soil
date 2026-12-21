package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/unit/base"
	"net/http"
	"testing"
)

func TestClaimWithoutOwnerIsRejected(t *testing.T) {
	s := base.New(t)
	r, e := s.GeneratedClient().PutClaimWithResponse(
		context.Background(),
		client.PutClaimJSONRequestBody{Item: "jira-ABC-1"},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusBadRequest, r.StatusCode())
}
