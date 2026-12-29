package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_board"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/web/concern_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"testing"
	"time"
)

func TestConcernCardListsOldestAndLeadsToRest(t *testing.T) {
	now := timeConstant.ClockTesterStart
	b := concern_board.New()
	b.Read = true
	c := b.Card("gitlab", "stale_request")
	c.Page = "https://lab.example"

	for i := range 12 {
		c.Concerns = append(
			c.Concerns,
			concern.New(
				"stale_request",
				fmt.Sprintf("!%d", i),
				fmt.Sprintf("bump %d", i),
				now.AddDate(0, 0, -24),
				fmt.Sprintf("https://alfa.example/%d", i),
			),
		)
	}

	body := web_tester.New(t).Render(concern_page.Board(b, now))
	markup := markup_tester.New(t)
	markup.AssertText("Stale request", body, "article h4")
	markup.AssertText("gitlab", body, "article .card-subtitle")
	markup.AssertText("12", body, "article .badge")
	markup.AssertText("bump 0", body, `li a[href="https://alfa.example/0"]`)
	markup.AssertText("24 days", body, "li .concern-age")
	markup.AssertCount(4, body, "li")
	markup.AssertText("and 9 more", body, `li a[href="https://lab.example"]`)
}

func TestConcernBoardWaitingBeforeUnread(t *testing.T) {
	b := concern_board.New()
	b.Card("alfa", "old").Reason = "away"
	c := b.Card("bravo", "old")
	c.Concerns = append(
		c.Concerns,
		concern.New("old", "one", "", time.Time{}, ""),
	)
	b.Sort()
	assert.String(t, "bravo", b.Cards[0].Service)
	assert.String(t, "alfa", b.Cards[1].Service)
}

func TestConcernPageTellsNothingFromUnread(t *testing.T) {
	b := concern_board.New()
	render := func() string {
		return web_tester.New(t).Render(concern_page.Board(b, time.Now()))
	}
	assert.StringContains(t, "Not read yet", render())
	b.Read = true
	assert.StringContains(t, "Nothing is waiting", render())
	b.Reason = "away"
	assert.StringNotContains(t, "Nothing is waiting", render())
	assert.StringContains(t, "may be out of date: away", render())
}
