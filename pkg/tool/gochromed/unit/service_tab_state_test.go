package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/remediable"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/unit/service_tester"
	"testing"
)

func TestTabStatesHidesLoadedTabsButCountsThem(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab("alfa", "Alfa", "https://alfa.example")
	o.Chromium.AddTab("bravo", "Bravo", "https://bravo.example")
	o.SeedPage("alfa", constant.TabStateLoaded)
	o.SeedPage("bravo", "loading")
	v, e := o.Service().TabStates(t.Context(), selector.New("", "", ""), false)
	assert.FatalOnError(t, e)
	assert.Integer(t, 2, v.Total)
	assert.Integer(t, 1, v.Loaded)
	assert.Integer(t, 1, len(v.Tabs))
	assert.String(t, "bravo", v.Tabs[0].Identifier)
	assert.String(t, "loading", v.Tabs[0].Ready)
}

func TestTabStatesIncludesLoadedTabsWhenAsked(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab("alfa", "Alfa", "https://alfa.example")
	o.Chromium.AddTab("bravo", "Bravo", "https://bravo.example")
	o.SeedPage("alfa", constant.TabStateLoaded)
	o.SeedPage("bravo", "loading")
	v, e := o.Service().TabStates(t.Context(), selector.New("", "", ""), true)
	assert.FatalOnError(t, e)
	assert.Integer(t, 2, len(v.Tabs))
}

func TestTabStatesSkipsIframeTargets(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab("alfa", "Alfa", "https://alfa.example/laan1995.pdf")
	o.Chromium.AddIframe("frame", "Alfa", "https://alfa.example/laan1995.pdf")
	o.SeedPage("alfa", "loading")
	o.SeedPage("frame", "loading")
	v, e := o.Service().TabStates(t.Context(), selector.New("", "", ""), false)
	assert.FatalOnError(t, e)
	assert.Integer(t, 1, v.Total)
	assert.Integer(t, 1, len(v.Tabs))
	assert.String(t, "alfa", v.Tabs[0].Identifier)
}

func TestTabStatesReportsFrozenTabAsAsleep(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab("alfa", "Alfa", "https://alfa.example")
	o.SeedFailingPage(
		"alfa",
		remediable.Wrap(
			timeout.Format("browser tab: did not answer"),
			"wake_tab",
			"a sleeping tab answers once activated",
		),
	)
	v, e := o.Service().TabStates(t.Context(), selector.New("", "", ""), false)
	assert.FatalOnError(t, e)
	assert.Integer(t, 0, v.Loaded)
	assert.Integer(t, 1, len(v.Tabs))
	assert.String(t, "asleep", v.Tabs[0].Ready)
}

func TestTabStatesPassesOnBrokenBrowser(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab("alfa", "Alfa", "https://alfa.example")
	o.SeedFailingPage("alfa", timeout.Format("websocket gone"))
	_, e := o.Service().TabStates(t.Context(), selector.New("", "", ""), false)
	assert.True(t, timeout.Is(e))
}

func TestTabStatesReportsOneTabByTitle(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab("alfa", "Alfa", "https://alfa.example")
	o.Chromium.AddTab("bravo", "Bravo", "https://bravo.example")
	o.SeedPage("alfa", "loading")
	o.SeedPage("bravo", "interactive")
	v, e := o.Service().TabStates(
		t.Context(),
		selector.New("", "Bravo", ""),
		false,
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 1, v.Total)
	assert.Integer(t, 1, len(v.Tabs))
	assert.String(t, "bravo", v.Tabs[0].Identifier)
	assert.String(t, "interactive", v.Tabs[0].Ready)
}

func TestTabStatesReportsSelectedTabThoughLoaded(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab("alfa", "Alfa", "https://alfa.example")
	o.SeedPage("alfa", constant.TabStateLoaded)
	v, e := o.Service().TabStates(
		t.Context(),
		selector.New("alfa", "", ""),
		false,
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 1, v.Loaded)
	assert.Integer(t, 1, len(v.Tabs))
	assert.String(t, "complete", v.Tabs[0].Ready)
}

func TestTabStatesRefusesUnknownTab(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab("alfa", "Alfa", "https://alfa.example")
	o.SeedPage("alfa", "loading")
	_, e := o.Service().TabStates(
		t.Context(),
		selector.New("charlie", "", ""),
		false,
	)
	assert.True(t, not_found.Is(e))
}
