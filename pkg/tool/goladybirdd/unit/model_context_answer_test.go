package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/base"
	"testing"
)

func TestModelContextAnswersQuietClassWithoutCapture(t *testing.T) {
	s := base.New(t)
	assert.StringContains(
		t,
		"browser has no tab open",
		s.Served().Connect(t).MustCallToolError(
			constant.Click,
			map[string]any{"tab_id": "ghost", "uid": "e1"},
		),
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestModelContextCapturesUnclassifiedFailure(t *testing.T) {
	s := base.New(t)
	s.Client.AddContext("alfa", "https://alfa.example/")
	s.Page("Probe", "Press")
	c := s.Served().Connect(t)
	c.MustCallTool(constant.Snapshot, map[string]any{"tab_id": "alfa"})
	s.Client.Refuse(constant.ClickScript, errors.New("click went nowhere"))
	assert.StringContains(
		t,
		"click went nowhere",
		c.MustCallToolError(
			constant.Click,
			map[string]any{"tab_id": "alfa", "uid": "e1", "snapshot": false},
		),
	)
	assert.Count(t, 1, s.Reporter.Events())
}
