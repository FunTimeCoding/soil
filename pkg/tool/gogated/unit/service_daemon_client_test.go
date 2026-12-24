package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"testing"
)

func TestDaemonClientCallingKeepsItsName(t *testing.T) {
	b := base.New(t)
	r, e := b.Service().RegisterClient(
		t.Context(),
		register_client.NewFleetRequest("alfa", nil, []string{"bravo"}, nil),
	)
	assert.NoError(t, e)
	assert.String(t, "alfa", r.ClientIdentifier)
	row, f := b.Store().ClientRow(t.Context(), "alfa")
	assert.NoError(t, f)
	assert.String(t, "client_credentials", row.GrantTypes)
	assert.String(t, "bravo", row.Audiences)
	assert.String(t, "", row.RedirectLocators)
}

func TestDaemonClientSignsInAndCalls(t *testing.T) {
	b := base.New(t)
	_, e := b.Service().RegisterClient(
		t.Context(),
		register_client.NewFleetRequest(
			"alfa",
			[]string{"https://alfa.example/callback"},
			[]string{"bravo", "charlie"},
			nil,
		),
	)
	assert.NoError(t, e)
	row, f := b.Store().ClientRow(t.Context(), "alfa")
	assert.NoError(t, f)
	assert.String(
		t,
		"authorization_code refresh_token client_credentials",
		row.GrantTypes,
	)
	assert.String(t, "code", row.ResponseTypes)
	assert.String(t, "https://alfa.example/callback", row.RedirectLocators)
	assert.String(t, "bravo charlie", row.Audiences)
}

func TestDaemonClientNameTakenRefused(t *testing.T) {
	b := base.New(t)
	_, e := b.Service().RegisterClient(
		t.Context(),
		register_client.NewFleetRequest("alfa", nil, []string{"bravo"}, nil),
	)
	assert.NoError(t, e)
	_, f := b.Service().RegisterClient(
		t.Context(),
		register_client.NewFleetRequest("alfa", nil, []string{"charlie"}, nil),
	)
	assert.True(t, conflict.Is(f))
}

func TestDaemonClientCallingNeedsName(t *testing.T) {
	b := base.New(t)
	_, e := b.Service().RegisterClient(
		t.Context(),
		register_client.NewFleetRequest("", nil, []string{"bravo"}, nil),
	)
	assert.True(t, validation.Is(e))
}

func TestDaemonClientNeedsRedirectOrDaemon(t *testing.T) {
	b := base.New(t)
	_, e := b.Service().RegisterClient(
		t.Context(),
		register_client.NewFleetRequest("alfa", nil, nil, nil),
	)
	assert.True(t, validation.Is(e))
}

func TestUpdateAudienceGivesSignInClientCredentials(t *testing.T) {
	b := base.New(t)
	_, e := b.Service().RegisterClient(
		t.Context(),
		register_client.NewFleetRequest(
			"alfa",
			[]string{"https://alfa.example/callback"},
			nil,
			nil,
		),
	)
	assert.NoError(t, e)
	row, f := b.Service().UpdateClient(
		t.Context(),
		"alfa",
		nil,
		nil,
		nil,
		nil,
		"",
		[]string{"bravo"},
	)
	assert.NoError(t, f)
	assert.String(
		t,
		"authorization_code refresh_token client_credentials",
		row.GrantTypes,
	)
	assert.String(t, "bravo", row.Audiences)
}

func TestUpdateAudienceReplacesList(t *testing.T) {
	b := base.New(t)
	_, e := b.Service().RegisterClient(
		t.Context(),
		register_client.NewFleetRequest("alfa", nil, []string{"bravo"}, nil),
	)
	assert.NoError(t, e)
	row, f := b.Service().UpdateClient(
		t.Context(),
		"alfa",
		nil,
		nil,
		nil,
		nil,
		"",
		[]string{"charlie", "delta"},
	)
	assert.NoError(t, f)
	assert.String(t, "client_credentials", row.GrantTypes)
	assert.String(t, "charlie delta", row.Audiences)
}

func TestUpdateAudienceKeepsPublicClientWithoutClientCredentials(t *testing.T) {
	b := base.New(t)
	_, e := b.Service().RegisterClient(
		t.Context(),
		register_client.NewFleetRequest(
			"alfa",
			[]string{"http://127.0.0.1/callback"},
			[]string{"bravo"},
			nil,
		).WithPublic(),
	)
	assert.NoError(t, e)
	row, f := b.Service().UpdateClient(
		t.Context(),
		"alfa",
		nil,
		nil,
		nil,
		nil,
		"",
		[]string{"bravo", "charlie"},
	)
	assert.NoError(t, f)
	assert.String(t, "authorization_code refresh_token", row.GrantTypes)
	assert.String(t, "bravo charlie", row.Audiences)
}
