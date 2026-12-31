package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/gitlab_tester"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestConcernsStaleRequestsOldestFirst(t *testing.T) {
	o := service_tester.New(t)
	c := o.Alfa()
	c.SeedProject(1, "group", "app")
	c.SeedProject(2, "group", "other")
	c.AddRequest(gitlab_tester.Request(1, 3, "young", 6))
	c.AddRequest(gitlab_tester.Request(1, 4, "old", 8))
	c.AddRequest(gitlab_tester.Request(2, 5, "oldest", 24))
	assert.Count(t, 0, o.Service().RefreshStaleRequests(t.Context()))
	r := o.Service().ConcernTracker().Report()
	assert.Count(t, 2, r.Concerns)
	assert.String(t, "stale_request", r.Concerns[0].Kind)
	assert.String(t, "!5", r.Concerns[0].Subject)
	assert.String(t, "oldest", r.Concerns[0].Reason)
	assert.String(t, "https://alfa.example/5", r.Concerns[0].Link)
	assert.False(t, r.Concerns[0].StartTime.IsZero())
	assert.String(t, "old", r.Concerns[1].Reason)
	assert.Integer(t, 0, len(r.Unchecked))
	assert.String(t, "https://lab.example", r.Page)
}

func TestConcernsUncheckedBeforeFirstRead(t *testing.T) {
	r := service_tester.New(t).Service().ConcernTracker().Report()
	assert.Count(t, 0, r.Concerns)
	assert.String(t, "alfa: not read yet", r.Unchecked[constant.StaleRequest])
}

func TestConcernsOutageUncheckedWithLastRequestsKept(t *testing.T) {
	o := service_tester.New(t)
	c := o.Alfa()
	c.SeedProject(1, "group", "app")
	c.AddRequest(gitlab_tester.Request(1, 4, "old", 8))
	assert.Count(t, 0, o.Service().RefreshStaleRequests(t.Context()))
	c.Fail(c.ProjectMergeRequests, outage_tester.RefusedDial())
	assert.Count(t, 1, o.Service().RefreshStaleRequests(t.Context()))
	r := o.Service().ConcernTracker().Report()
	assert.Count(t, 1, r.Concerns)
	assert.StringContains(t, "alfa: ", r.Unchecked[constant.StaleRequest])
	c.Fail(c.ProjectMergeRequests, nil)
}

func TestConcernsCheckedAgainOnceReadSucceeds(t *testing.T) {
	o := service_tester.New(t)
	c := o.Alfa()
	c.SeedProject(1, "group", "app")
	c.Fail(c.ProjectMergeRequests, errors.New("refused"))
	assert.Count(t, 1, o.Service().RefreshStaleRequests(t.Context()))
	assert.Integer(t, 1, len(o.Service().ConcernTracker().Report().Unchecked))
	c.Fail(c.ProjectMergeRequests, nil)
	assert.Count(t, 0, o.Service().RefreshStaleRequests(t.Context()))
	assert.Integer(t, 0, len(o.Service().ConcernTracker().Report().Unchecked))
}

func TestConcernsOneInstanceAwayLeavesOtherRead(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithInstances(
			constant.FixtureInstance,
			constant.FixtureOtherInstance,
		),
	)
	o.Alfa().Fail(o.Alfa().Projects, outage_tester.RefusedDial())
	o.Bravo().SeedProject(1, "group", "app")
	o.Bravo().AddRequest(gitlab_tester.Request(1, 4, "old", 8))
	assert.Count(t, 1, o.Service().RefreshStaleRequests(t.Context()))
	r := o.Service().ConcernTracker().Report()
	assert.Count(t, 1, r.Concerns)
	assert.StringContains(t, "alfa: ", r.Unchecked[constant.StaleRequest])
	assert.StringNotContains(t, "bravo", r.Unchecked[constant.StaleRequest])
}

func TestStaleRequestsRefreshNotifiesOnlyOnChange(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	o.Alfa().SeedProject(1, "group", "app")
	o.Alfa().AddRequest(gitlab_tester.Request(1, 4, "old", 8))
	n := s.Notifier().Subscribe()
	defer s.Notifier().Unsubscribe(n)
	assert.Count(t, 0, s.RefreshStaleRequests(t.Context()))
	assert.Signalled(t, n)
	assert.Count(t, 0, s.RefreshStaleRequests(t.Context()))
	assert.NotSignalled(t, n)
}
