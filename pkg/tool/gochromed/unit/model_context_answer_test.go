package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/unit/base"
	"testing"
)

func TestModelContextAnswersUnknownTabWithoutCapture(t *testing.T) {
	s := base.New(t)
	s.Chromium.AddTab("alfa", "Alfa", "https://alfa.example")
	s.Served().Connect(t).MustCallToolError(
		constant.TabState,
		map[string]any{"tab_id": "charlie"},
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestModelContextCapturesUnclassifiedFailure(t *testing.T) {
	s := base.New(t)
	s.Chromium.AddTab("alfa", "Alfa", "https://alfa.example")
	s.SeedFailingPage("alfa", errors.New("page answered nonsense"))
	assert.StringContains(
		t,
		"page answered nonsense",
		s.Served().Connect(t).MustCallToolError(
			constant.TabState,
			map[string]any{"tab_id": "alfa"},
		),
	)
	assert.Count(t, 1, s.Reporter.Events())
}
