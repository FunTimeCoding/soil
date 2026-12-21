package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"github.com/funtimecoding/soil/pkg/chat/mattermost_client_tester"
	"github.com/funtimecoding/soil/pkg/errors"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestNewDialsNothingAndLooksUpTeamOnFirstUse(t *testing.T) {
	var lookups atomic.Int64
	r := mattermost_client_tester.New(
		t,
		func(m *http.ServeMux) {
			m.HandleFunc(
				"/api/v4/teams/name/alfa",
				func(w http.ResponseWriter, _ *http.Request) {
					if lookups.Add(1) == 1 {
						w.WriteHeader(http.StatusServiceUnavailable)

						return
					}

					_, e := w.Write([]byte(`{"id":"team-alfa","name":"alfa"}`))
					errors.Panic(e)
				},
			)
		},
		mattermost.WithTeam("alfa"),
	)
	c := r.Client()
	assert.Integer(t, 0, r.Accepted())
	assert.Integer(t, int64(0), lookups.Load())
	_, e := c.DefaultTeam(t.Context())
	assert.Error(t, e)
	v, f := c.DefaultTeam(t.Context())
	assert.NoError(t, f)
	assert.String(t, "team-alfa", v.Id)
	_, g := c.DefaultTeam(t.Context())
	assert.NoError(t, g)
	assert.Integer(t, int64(2), lookups.Load())
}
