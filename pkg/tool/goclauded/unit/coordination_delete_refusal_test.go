package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"net/http"
	"testing"
)

func TestDeletingSessionWithTranscriptNeedsConfirmation(t *testing.T) {
	s := base.New(t, base.WithSessionFile("doomed", "some-slug"))
	r, e := s.RESTClient().DeleteSessionWithResponse(
		t.Context(),
		"doomed",
		&client.DeleteSessionParams{},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusConflict, r.StatusCode())
	assert.String(
		t,
		"session has a transcript, confirmation required",
		r.JSON409.Error,
	)
	assert.NotNil(t, s.Store.GetSession("doomed"))
}

func TestDeletingUnknownSessionIsNotFound(t *testing.T) {
	s := base.New(t)
	r, e := s.RESTClient().DeleteSessionWithResponse(
		t.Context(),
		"ghost",
		&client.DeleteSessionParams{},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusNotFound, r.StatusCode())
	assert.String(t, "session not found: ghost", r.JSON404.Error)
	assert.Count(t, 0, s.Reporter.Events())
}
