package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/web_request_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_page"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestUnknownDecisionIsNotFound(t *testing.T) {
	status, _ := web_request_tester.Send(
		t,
		base.New(t),
		decision_page.Path(999, true),
		nil,
	)
	assert.Integer(t, http.StatusNotFound, status)
}

func TestOverlongReplyAlertsAtForm(t *testing.T) {
	s := base.New(t)
	d, e := s.Store.Store.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, e)
	status, page := web_request_tester.Send(
		t,
		s,
		fmt.Sprintf(
			"%s?%s=%d",
			constant.ReplyPath,
			constant.IdentifierParameter,
			d.Identifier,
		),
		url.Values{
			constant.ContentParameter: {
				strings.Repeat("x", constant.MaximumTurnLength+1),
			},
		},
	)
	assert.Integer(t, http.StatusOK, status)
	assert.StringContains(t, `role="alert"`, page)
	assert.StringContains(t, "the limit is 300", page)
}
