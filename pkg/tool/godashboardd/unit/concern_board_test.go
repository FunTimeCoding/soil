package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_board"
	"testing"
	"time"
)

func TestConcernBoardCountsOnlyCardsWithConcerns(t *testing.T) {
	b := concern_board.New()
	b.Card("alfa", "old").Reason = "away"
	c := b.Card("bravo", "old")
	c.Concerns = append(
		c.Concerns,
		concern.New("old", "one", "", time.Time{}, ""),
		concern.New("old", "two", "", time.Time{}, ""),
	)
	assert.Integer(t, 1, b.CardCount())
}

func TestConcernBoardCompleteOnlyWhenEverythingWasChecked(t *testing.T) {
	b := concern_board.New()
	assert.False(t, b.Complete())
	b.Read = true
	assert.True(t, b.Complete())
	c := b.Card("alfa", "old")
	assert.True(t, b.Complete())
	c.Reason = "away"
	assert.False(t, b.Complete())
	c.Reason = ""
	b.Reason = "refused"
	assert.False(t, b.Complete())
}
