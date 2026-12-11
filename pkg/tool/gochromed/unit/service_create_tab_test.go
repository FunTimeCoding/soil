package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol/mock_protocol"
	"github.com/funtimecoding/soil/pkg/errors/remediable"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/unit/service_tester"
	"testing"
)

func TestCreateTabAnswersLoadedState(t *testing.T) {
	o := service_tester.New(t)
	p := mock_protocol.New()
	p.SetEvaluation(constant.TabStateLoaded)
	o.Chromium.SetPage("tab1", p)
	v, e := o.Service().CreateTab(
		t.Context(),
		"https://alfa.example/laan1995.pdf",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "tab1", v.Identifier)
	assert.String(t, "https://alfa.example/laan1995.pdf", v.Locator)
	assert.String(t, "complete", v.Ready)
}

func TestCreateTabAnswersUnfinishedLoad(t *testing.T) {
	o := service_tester.New(t)
	p := mock_protocol.New()
	p.SetEvaluation("loading")
	o.Chromium.SetPage("tab1", p)
	v, e := o.Service().CreateTab(
		t.Context(),
		"https://alfa.example/laan1995.pdf",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "loading", v.Ready)
}

func TestCreateTabAnswersUnreachableTabAsAsleep(t *testing.T) {
	o := service_tester.New(t)
	p := mock_protocol.New()
	p.SetFailure(
		remediable.Wrap(
			timeout.Format("browser tab: did not answer"),
			"wake_tab",
			"a sleeping tab answers once activated",
		),
	)
	o.Chromium.SetPage("tab1", p)
	v, e := o.Service().CreateTab(
		t.Context(),
		"https://alfa.example/laan1995.pdf",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "asleep", v.Ready)
}

func TestCreateTabPassesOnBrokenBrowser(t *testing.T) {
	o := service_tester.New(t)
	p := mock_protocol.New()
	p.SetFailure(timeout.Format("websocket gone"))
	o.Chromium.SetPage("tab1", p)
	_, e := o.Service().CreateTab(
		t.Context(),
		"https://alfa.example/laan1995.pdf",
	)
	assert.True(t, timeout.Is(e))
}

func TestCreateTabRefusesEmptyLocator(t *testing.T) {
	_, e := service_tester.New(t).Service().CreateTab(t.Context(), "")
	assert.True(t, validation.Is(e))
}
