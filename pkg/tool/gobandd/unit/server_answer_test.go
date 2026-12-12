package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/base"
	"testing"
)

func TestUnclassifiedFailureAnswersItsOwnTextAndIsCaptured(t *testing.T) {
	s := base.New(t)
	stalled := errors.New("engine stalled")
	s.Alfa().Fail(stalled)
	r, e := s.GeneratedClient().GetStatusWithResponse(
		t.Context(),
		&client.GetStatusParams{Instance: new("alfa")},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 500, r.StatusCode())
	assert.StringContains(t, "engine stalled", r.JSON500.Error)
	assert.True(t, r.JSON500.EventIdentifier != "")
	assert.Count(t, 1, s.Reporter.Events())
	assert.ErrorIs(t, s.Reporter.Events()[0].Error, stalled)
}
