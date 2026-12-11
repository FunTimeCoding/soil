package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/mattermost_client_tester"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/dropped"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/web/detail_error"
	"testing"
)

func TestClientClassifiesRefusals(t *testing.T) {
	c := mattermost_client_tester.New(
		t,
		mattermost_client_tester.StatusUpstream,
	).Client()
	_, e := c.FindPost(t.Context(), "forbidden")
	assert.True(t, forbidden.Is(e))
	_, f := c.FindPost(t.Context(), "missing")
	assert.True(t, not_found.Is(f))
	_, g := c.FindPost(t.Context(), "proxied")
	assert.True(t, unavailable.Is(g))
}

func TestUnauthorizedTokenStaysFault(t *testing.T) {
	c := mattermost_client_tester.New(
		t,
		mattermost_client_tester.StatusUpstream,
	).Client()
	_, e := c.FindPost(t.Context(), "unauthorized")
	assert.True(t, classify.Reportable(e))
	_, okay := e.(*detail_error.Detail)
	assert.True(t, okay)
}

func TestUnknownStatusKeepsItsDetail(t *testing.T) {
	c := mattermost_client_tester.New(
		t,
		mattermost_client_tester.StatusUpstream,
	).Client()
	_, e := c.FindPost(t.Context(), "teapot")
	d, okay := e.(*detail_error.Detail)
	assert.True(t, okay)
	assert.StringContains(t, "418", d.Status)
}

func TestTruncatedBodyIsDropped(t *testing.T) {
	c := mattermost_client_tester.New(
		t,
		mattermost_client_tester.StatusUpstream,
	).Client()
	_, e := c.FindPost(t.Context(), "truncated")
	assert.True(t, dropped.Is(e))
}

func TestEmptyRefusalKeepsItsStatus(t *testing.T) {
	c := mattermost_client_tester.New(
		t,
		mattermost_client_tester.StatusUpstream,
	).Client()
	_, e := c.FindPost(t.Context(), "hollow")
	assert.True(t, not_found.Is(e))
}

func TestTransportFailureKeepsItsCause(t *testing.T) {
	r := mattermost_client_tester.New(
		t,
		mattermost_client_tester.StatusUpstream,
	)
	c := r.Client()
	r.Stop()
	_, e := c.FindPost(t.Context(), "missing")
	assert.NotNil(t, connection.Classify(e))
}
