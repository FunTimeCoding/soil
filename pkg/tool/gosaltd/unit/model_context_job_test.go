package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/salt/face"
	"github.com/funtimecoding/soil/pkg/provision/salt/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/unit/service_tester"
	"testing"
)

func TestExecuteStartsJobReadBackByIdentifier(t *testing.T) {
	m := mock_client.New(t)
	s := base.New(
		t,
		service_tester.WithMaster(func() face.SaltClient { return m }),
	)
	c := s.Served().Connect(t)
	defer c.Close()
	started := c.MustCallToolNotation(
		constant.Execute,
		map[string]any{
			constant.Target:    "web*",
			constant.Function:  "test.ping",
			constant.Arguments: []string{"alfa"},
		},
	)
	identifier, _ := started[constant.Identifier].(string)
	assert.StringContains(
		t,
		identifier,
		c.MustCallTool(constant.Jobs, map[string]any{}),
	)
	job := c.MustCallToolNotation(
		constant.Job,
		map[string]any{constant.Identifier: identifier},
	)
	assert.Any(t, "test.ping", job["Function"])
	assert.Any(t, "web*", job["Target"])
	assert.Any(t, []any{"alfa"}, job["Arguments"])
}

func TestUnknownJobIsNotFound(t *testing.T) {
	m := mock_client.New(t)
	s := base.New(
		t,
		service_tester.WithMaster(func() face.SaltClient { return m }),
	)
	c := s.Served().Connect(t)
	defer c.Close()
	assert.StringContains(
		t,
		"not found",
		c.MustCallToolError(
			constant.Job,
			map[string]any{constant.Identifier: "ghost"},
		),
	)
}
