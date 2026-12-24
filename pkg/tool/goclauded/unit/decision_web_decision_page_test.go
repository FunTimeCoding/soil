package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_queue_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_page"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_session_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"strings"
	"testing"
)

func TestGridPreservesEveryCard(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		[]string{"narrow", "wide"},
		nil,
	)
	assert.NoError(t, e)
	page := web_tester.New(t).Render(
		decision_session_page.Grid(s.Decisions(stringsConstant.LowerAlfa)),
	)
	assert.StringContains(
		t,
		fmt.Sprintf(`id="decision-%d" hx-preserve="true"`, d.Identifier),
		page,
	)
	assert.True(
		t,
		!strings.Contains(
			web_tester.New(t).Render(decision_page.Card(d)),
			"hx-preserve",
		),
	)
}

func TestOpenedCardKeepsItsFormsOutsideLiveRegions(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		[]string{"narrow", "wide"},
		nil,
	)
	assert.NoError(t, e)
	page := web_tester.New(t).Render(decision_page.Hero(d, "", ""))
	markup_tester.New(t).AssertCount(2, page, `input[type="text"]`)
	markup_tester.New(t).AssertCount(0, page, `[sse-swap] input[type="text"]`)
	markup_tester.New(t).AssertCount(4, page, "[sse-swap]")
}
