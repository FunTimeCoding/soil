package unit

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/remediable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/web/error_response"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestErrorResponseCarriesClassAcrossRefusal(t *testing.T) {
	body, e := json.Marshal(
		error_response.New(ambiguous.Format("two devices named %s", "alfa")),
	)
	assert.FatalOnError(t, e)
	assert.String(
		t,
		`{"error":"two devices named alfa","class":"ambiguous"}`,
		string(body),
	)
	f := refusal.New(
		"update device",
		upstream_server.Answered(t, http.StatusBadRequest),
		body,
	)
	assert.True(t, ambiguous.Is(f))
	assert.False(t, validation.Is(f))
}

func TestErrorResponseCarriesRemedy(t *testing.T) {
	body, e := json.Marshal(
		error_response.New(remediable.Format("sign_in", "session expired")),
	)
	assert.FatalOnError(t, e)
	assert.String(
		t,
		`{"error":"session expired","remedy":"sign_in"}`,
		string(body),
	)
}

func TestErrorResponseLeavesUncarriedClassOut(t *testing.T) {
	body, e := json.Marshal(
		error_response.New(not_found.Format("no %s", "bravo")),
	)
	assert.FatalOnError(t, e)
	assert.String(t, `{"error":"no bravo","class":"not_found"}`, string(body))
	g, f := json.Marshal(error_response.New(http.ErrHandlerTimeout))
	assert.FatalOnError(t, f)
	assert.String(t, `{"error":"http: Handler timeout"}`, string(g))
}
