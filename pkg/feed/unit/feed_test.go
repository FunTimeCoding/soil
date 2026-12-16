package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/feed"
	"github.com/funtimecoding/soil/pkg/feed/unit/feed_tester"
	"testing"
)

func TestCutKeepsLimitAndReportsMore(t *testing.T) {
	p := feed.Cut([]uint{4, 5, 6}, 3, 2, feed_tester.Identity)
	assert.Any(t, []uint{4, 5}, p.Records)
	assert.Integer(t, 5, int(p.Next))
	assert.True(t, p.More)
}

func TestCutShortPageHasNoMore(t *testing.T) {
	p := feed.Cut([]uint{4, 5}, 3, 2, feed_tester.Identity)
	assert.Any(t, []uint{4, 5}, p.Records)
	assert.Integer(t, 5, int(p.Next))
	assert.False(t, p.More)
}

func TestEmptyPageKeepsCursor(t *testing.T) {
	p := feed.Cut([]uint{}, 7, 2, feed_tester.Identity)
	assert.Integer(t, 0, len(p.Records))
	assert.Integer(t, 7, int(p.Next))
	assert.False(t, p.More)
}

func TestNewTakesMoreAsGiven(t *testing.T) {
	p := feed.New([]uint{8}, 7, true, feed_tester.Identity)
	assert.Integer(t, 8, int(p.Next))
	assert.True(t, p.More)
}
