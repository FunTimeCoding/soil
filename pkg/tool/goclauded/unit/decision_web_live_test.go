package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/event_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/web_request_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_page"
	"github.com/funtimecoding/soil/pkg/web/subscription"
	"net/http"
	"testing"
)

func TestDecisionsPageListsSessionsAndCounters(t *testing.T) {
	s := base.New(t)
	_, e := s.Store.Store.PushDecision(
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
		constant.DecisionSessionsPath,
		nil,
	)
	assert.Integer(t, http.StatusOK, status)
	assert.StringContains(t, "alfa", page)
	assert.StringContains(t, "/decisions/counters", page)
}

func TestDecisionRendersItsCard(t *testing.T) {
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
		decision_page.Path(d.Identifier, true),
		nil,
	)
	assert.Integer(t, http.StatusOK, status)
	assert.StringContains(t, "which entry rule?", page)
}

func TestDecisionStreamPushesSessionList(t *testing.T) {
	s := base.New(t)
	_, e := s.Store.Store.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, e)
	v := event_tester.New(t)
	events, disconnect := v.SubscribeQuery(
		s,
		subscription.Query(constant.DecisionSessionsEvent),
	)
	defer disconnect()
	pushed := v.NextNamed(events, constant.DecisionSessionsEvent)
	assert.StringContains(t, "alfa", pushed.Payload)
}
