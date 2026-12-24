package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/event_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_web_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/web_request_tester"
	"github.com/funtimecoding/soil/pkg/web/subscription"
	"net/http"
	"net/url"
	"slices"
	"testing"
)

func TestSeedsPageListsSeedsWithSorting(t *testing.T) {
	s := base.New(t)
	seed_web_tester.ThreeSeeds(t, s)
	status, page := web_request_tester.Send(t, s, constant.SeedsPath, nil)
	assert.Integer(t, http.StatusOK, status)
	assert.StringContains(t, "charlie", page)
	assert.StringContains(t, "Sortable.min.js", page)
	assert.StringContains(t, "/seeds/reorder", page)
}

func TestSeedReorderRouteMovesSeeds(t *testing.T) {
	s := base.New(t)
	seed_web_tester.ThreeSeeds(t, s)
	before, e := s.Store.Store.Seeds(t.Context())
	assert.NoError(t, e)
	var reversed []string

	for _, s := range slices.Backward(before) {
		reversed = append(reversed, fmt.Sprint(s.Identifier))
	}

	status, _ := web_request_tester.Send(
		t,
		s,
		constant.SeedReorderPath,
		url.Values{constant.ItemParameter: reversed},
	)
	assert.Integer(t, http.StatusNoContent, status)
	after, f := s.Store.Store.Seeds(t.Context())
	assert.NoError(t, f)
	assert.String(t, "charlie", after[0].Name)
}

func TestSeedStreamPushesTable(t *testing.T) {
	s := base.New(t)
	seed_web_tester.ThreeSeeds(t, s)
	v := event_tester.New(t)
	events, disconnect := v.SubscribeQuery(
		s,
		subscription.Query(constant.Seeds),
	)
	defer disconnect()
	pushed := v.NextNamed(events, constant.Seeds)
	assert.StringContains(t, "bravo", pushed.Payload)
}
