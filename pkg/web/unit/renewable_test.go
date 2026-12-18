package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/microsoft/graph"
	"github.com/funtimecoding/soil/pkg/provision/salt/session"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/claude_session/renewable_session"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/client_credentials"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/refresh_token"
	"github.com/funtimecoding/soil/pkg/web/types/renewing_authorizer"
	"testing"
)

func TestRenewingAuthorizersStayRenewable(t *testing.T) {
	renewable := []face.Renewable{
		(*client_credentials.Authorizer)(nil),
		(*refresh_token.Authorizer)(nil),
		(*renewable_session.Authorizer)(nil),
		(*graph.Client)(nil),
		(*session.Session)(nil),
		(*renewing_authorizer.Authorizer)(nil),
	}
	assert.Count(t, 6, renewable)
}
