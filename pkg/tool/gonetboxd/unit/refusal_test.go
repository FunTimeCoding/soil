package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/refusal_tester"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/service_tester"
	"net/http"
	"testing"
)

func TestRejectedCreateIsBadRequestWithoutSentry(t *testing.T) {
	status, events := refusal_tester.Create(t, validation.New("slug: exists"))
	assert.Integer(t, http.StatusBadRequest, status)
	assert.Integer(t, 0, events)
}

func TestRefusedChoiceRemovalBadRequestWithoutSentry(t *testing.T) {
	m := mock_client.New(t)
	m.Fail(
		m.RemoveChoiceSetChoice,
		validation.New(
			"non_field_errors: Cannot remove choice alfa as there are device objects which reference it.",
		),
	)
	s := base.New(t, service_tester.WithClient(m))
	response, e := s.GeneratedClient().RemoveChoiceSetChoiceWithResponse(
		context.Background(),
		"bravo",
		"alfa",
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusBadRequest, response.StatusCode())
	assert.StringContains(
		t,
		"Cannot remove choice alfa",
		response.JSON400.Error,
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestRefusedTokenIsCaptured(t *testing.T) {
	status, events := refusal_tester.Create(
		t,
		unexpected.Format("netbox status 403: no permission"),
	)
	assert.Integer(t, http.StatusInternalServerError, status)
	assert.Integer(t, 1, events)
}

func TestConflictWithoutConflictAnswerIsCaptured(t *testing.T) {
	status, events := refusal_tester.Create(
		t,
		conflict.Format("dependent objects"),
	)
	assert.Integer(t, http.StatusInternalServerError, status)
	assert.Integer(t, 1, events)
}

func TestRejectedCreateIsQuietToolFailure(t *testing.T) {
	m := mock_client.New(t)
	m.Fail(m.CreateSite, validation.New("slug: exists"))
	s := base.New(t, service_tester.WithClient(m))
	c := s.Tools()
	assert.StringContains(
		t,
		"slug: exists",
		c.MustCallToolError(
			constant.CreateSite,
			map[string]any{"name": "alfa"},
		),
	)
	assert.Count(t, 0, s.Reporter.Events())
}
