package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/dropped"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	gomonitord "github.com/funtimecoding/soil/pkg/tool/gomonitord/client"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/generated/client"
	"testing"
)

func TestMockClaimsReleasesAndStreams(t *testing.T) {
	m := mock_client.New()
	x := t.Context()
	_, e := m.PutClaim(x, "jira-ABC-1", "alfa@host.example")
	assert.NoError(t, e)
	_, f := m.PutClaim(x, "jira-ABC-1", "alfa@host.example")
	assert.NoError(t, f)
	claims, g := m.GetClaims(x)
	assert.NoError(t, g)
	assert.Count(t, 1, claims)
	b, h := m.Listen(x)
	assert.NoError(t, h)
	defer soilErrors.PanicClose(b)
	var streamed []client.Claim
	i := gomonitord.ReadClaims(b, func(v []client.Claim) { streamed = v })
	assert.True(t, dropped.Is(i))
	assert.Count(t, 1, streamed)
	assert.NoError(t, m.DeleteClaim(x, "jira-ABC-1", "alfa@host.example"))
	after, j := m.GetClaims(x)
	assert.NoError(t, j)
	assert.Count(t, 0, after)
	_, k := m.PutClaim(x, "jira-ABC-1", "")
	assert.True(t, validation.Is(k))
}

func TestMockFailsEveryOperation(t *testing.T) {
	m := mock_client.New()
	m.Failure = errors.New("alfa")
	x := t.Context()
	assert.Error(t, m.Reachable(x))
	_, e := m.GetClaims(x)
	assert.Error(t, e)
	_, f := m.PutClaim(x, "jira-ABC-1", "alfa@host.example")
	assert.Error(t, f)
	assert.Error(t, m.DeleteClaim(x, "jira-ABC-1", "alfa@host.example"))
	_, g := m.Listen(x)
	assert.Error(t, g)
}
