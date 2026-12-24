package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestRestCallsEmptyIsList(t *testing.T) {
	r, e := base.New(t).RESTClient().GetSessionsCallsWithResponse(
		t.Context(),
		&client.GetSessionsCallsParams{Tool: "Bash"},
	)
	assert.NoError(t, e)
	assert.Integer(t, 200, r.StatusCode())
	assert.Count(t, 0, r.JSON200.Calls)
}

func TestRestCallsUnreadableWindow(t *testing.T) {
	soon := "soon"
	r, e := base.New(t).RESTClient().GetSessionsCallsWithResponse(
		t.Context(),
		&client.GetSessionsCallsParams{Tool: "Bash", Since: &soon},
	)
	assert.NoError(t, e)
	assert.Integer(t, 400, r.StatusCode())
	assert.StringContains(
		t,
		"since is not a duration (24h, 7d): soon",
		r.JSON400.Error,
	)
}
