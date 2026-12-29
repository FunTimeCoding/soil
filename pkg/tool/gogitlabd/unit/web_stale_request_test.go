package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_entry"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/gitlab_tester"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/web/board_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"testing"
	"time"
)

func TestStaleCardShowsDaysAndGitLabLink(t *testing.T) {
	body := web_tester.New(t).Render(
		board_page.StaleRequests(
			[]*request_entry.Entry{
				request_entry.New(
					constant.FixtureInstance,
					gitlab_tester.Request(1, 4, "bump alfa", 24),
				),
			},
			time.Now(),
		),
	)
	markup := markup_tester.New(t)
	markup.AssertText("bump alfa", body, "article h4")
	markup.AssertText("!4", body, "article .card-subtitle")
	markup.AssertText("24 days", body, "article .badge")
	markup.AssertCount(1, body, `footer a[href="https://alfa.example/4"]`)
}

func TestStaleRequestsAbsentWhenEmpty(t *testing.T) {
	markup_tester.New(t).AssertCount(
		0,
		web_tester.New(t).Render(board_page.StaleRequests(nil, time.Now())),
		"h3",
	)
}
