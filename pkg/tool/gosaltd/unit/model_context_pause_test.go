package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/salt/face"
	"github.com/funtimecoding/soil/pkg/provision/salt/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/unit/service_tester"
	"testing"
)

func TestPauseShowsInStatusAndRunsUntilResumed(t *testing.T) {
	m := mock_client.New()
	s := base.New(
		t,
		service_tester.WithMaster(func() face.SaltClient { return m }),
	)
	c := s.Served().Connect(t)
	defer c.Close()
	paused := c.MustCallToolNotation(
		provisionConstant.PauseTool,
		map[string]any{provisionConstant.PauseReason: "state rewrite"},
	)
	assert.Any(t, "state rewrite", paused["reason"])
	status := c.MustCallToolNotation(
		provisionConstant.StatusTool,
		map[string]any{},
	)
	pause, _ := status["pause"].(map[string]any)
	assert.Any(t, "state rewrite", pause["reason"])
	runs := c.MustCallToolNotation(constant.Runs, map[string]any{})
	header, _ := runs["pause"].(map[string]any)
	assert.Any(t, "state rewrite", header["reason"])
	assert.StringContains(
		t,
		"pause lifted",
		c.MustCallTool(provisionConstant.ResumeTool, map[string]any{}),
	)
	resumed := c.MustCallToolNotation(
		provisionConstant.StatusTool,
		map[string]any{},
	)
	assert.Nil(t, resumed["pause"])
}

func TestPauseWithoutReasonIsRefused(t *testing.T) {
	m := mock_client.New()
	s := base.New(
		t,
		service_tester.WithMaster(func() face.SaltClient { return m }),
	)
	c := s.Served().Connect(t)
	defer c.Close()
	assert.StringContains(
		t,
		"a pause needs a reason",
		c.MustCallToolError(
			provisionConstant.PauseTool,
			map[string]any{provisionConstant.PauseReason: " "},
		),
	)
}
