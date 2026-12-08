package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/habitica/tag"
	"github.com/funtimecoding/soil/pkg/habitica/task"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/unit/base"
	"net/http"
	"testing"
)

func TestWebService(t *testing.T) {
	s := base.New(t)
	c := s.GeneratedClient()
	x := context.Background()
	k := task.Stub()
	k.Identifier = "task-1"
	k.Text = "Deploy fleet"
	k.Type = "daily"
	s.Source.AddTask(k)
	g := tag.Stub()
	g.Identifier = "tag-1"
	g.Name = "deploy"
	s.Source.AddTag(g)
	tasks, e := c.GetTasksWithResponse(x, &client.GetTasksParams{})
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusOK, tasks.StatusCode())
	assert.FatalNotNil(t, tasks.JSON200)
	assert.Count(t, 1, *tasks.JSON200)
	tags, e := c.GetTagsWithResponse(x)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusOK, tags.StatusCode())
	assert.Count(t, 1, *tags.JSON200)
	stats, e := c.GetStatsWithResponse(x)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusOK, stats.StatusCode())
	assert.NotNil(t, stats.JSON200)
	score, e := c.ScoreTaskWithResponse(x, "task-1", client.Up)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusOK, score.StatusCode())
	gear, e := c.GetGearWithResponse(x)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusOK, gear.StatusCode())
	cron, e := c.RunCronWithResponse(x)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusOK, cron.StatusCode())
}
