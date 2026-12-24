package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/unit/store_tester"
	"testing"
)

func TestClaimingTwiceKeepsOneClaim(t *testing.T) {
	s := store_tester.New(t, notifier.New())
	_, e := s.ClaimItem(t.Context(), "jira-ABC-1", "alfa@host.example")
	assert.NoError(t, e)
	_, e = s.ClaimItem(t.Context(), "jira-ABC-1", "alfa@host.example")
	assert.NoError(t, e)
	v, e := s.Claims(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, v)
}

func TestTwoOwnersClaimSameItem(t *testing.T) {
	s := store_tester.New(t, notifier.New())
	_, e := s.ClaimItem(t.Context(), "jira-ABC-1", "alfa@host.example")
	assert.NoError(t, e)
	_, e = s.ClaimItem(t.Context(), "jira-ABC-1", "bravo@host.example")
	assert.NoError(t, e)
	v, e := s.Claims(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 2, v)
}

func TestReleaseRemovesOnlyOwnersClaim(t *testing.T) {
	s := store_tester.New(t, notifier.New())
	_, e := s.ClaimItem(t.Context(), "jira-ABC-1", "alfa@host.example")
	assert.NoError(t, e)
	_, e = s.ClaimItem(t.Context(), "jira-ABC-1", "bravo@host.example")
	assert.NoError(t, e)
	assert.NoError(t, s.Release(t.Context(), "jira-ABC-1", "alfa@host.example"))
	v, e := s.Claims(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, v)
	assert.String(t, "bravo@host.example", v[0].Owner)
}
