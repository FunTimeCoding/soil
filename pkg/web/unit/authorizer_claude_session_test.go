package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/mock_token_store"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/claude_session"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/refresh_token"
	"golang.org/x/oauth2"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClaudeSessionNamesSessionBesideCredential(t *testing.T) {
	q := httptest.NewRequest(http.MethodGet, "/target", nil)
	assert.FatalOnError(
		t,
		claude_session.New("Kilo", bearer.New("alfa")).Authorize(q),
	)
	assert.String(t, "Bearer alfa", q.Header.Get(constant.AuthorizationHeader))
	assert.String(t, "Kilo", q.Header.Get(constant.ClaudeSessionHeader))
}

func TestClaudeSessionRenewsOnlyRenewable(t *testing.T) {
	_, fixed := claude_session.New("Kilo", bearer.New("alfa")).(face.Renewable)
	assert.False(t, fixed)
	signed := refresh_token.New(
		"https://gate.test",
		"alfa",
		"bravo",
		t.TempDir(),
		mock_token_store.New(&oauth2.Token{RefreshToken: "charlie"}),
	)
	defer signed.Close()
	_, renewing := claude_session.New("Kilo", signed).(face.Renewable)
	assert.True(t, renewing)
}
