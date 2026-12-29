package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/service_tester"
	"gitlab.com/gitlab-org/api/client-go/v3"
	"testing"
	"time"
)

func TestDelayedMergeOnceVersionIsThreeDaysOld(t *testing.T) {
	o := service_tester.New(t)
	o.Alfa().SeedProject(constant.FixtureProject, "group", "app")
	young := o.SeedDelayed(1, 71*time.Hour)
	aged := o.SeedDelayed(2, 73*time.Hour)
	assert.Count(t, 0, o.MergeDelayed())
	assert.String(t, "opened", young.State)
	assert.String(t, "merged", aged.State)
}

func TestDelayedMergeTakesOneRequestPerTick(t *testing.T) {
	o := service_tester.New(t)
	o.Alfa().SeedProject(constant.FixtureProject, "group", "app")
	first := o.SeedDelayed(1, 100*time.Hour)
	second := o.SeedDelayed(2, 100*time.Hour)
	assert.Count(t, 0, o.MergeDelayed())
	assert.String(t, "merged", first.State)
	assert.String(t, "opened", second.State)
	assert.Count(t, 0, o.Service().MergeDelayed(t.Context()))
	assert.String(t, "merged", second.State)
}

func TestDelayedMergeLeavesRequestThatIsNotReady(t *testing.T) {
	for name, change := range map[string]func(v *gitlab.MergeRequest){
		"label removed since": func(v *gitlab.MergeRequest) { v.Labels = nil },
		"draft":               func(v *gitlab.MergeRequest) { v.Draft = true },
		"closed since":        func(v *gitlab.MergeRequest) { v.State = "closed" },
		"conflict":            func(v *gitlab.MergeRequest) { v.DetailedMergeStatus = "conflict" },
		"no pipeline":         func(v *gitlab.MergeRequest) { v.HeadPipeline = nil },
		"pipeline failed":     func(v *gitlab.MergeRequest) { v.HeadPipeline.Status = "failed" },
		"pipeline of older version": func(v *gitlab.MergeRequest) {
			v.HeadPipeline.SHA = "older"
		},
	} {
		t.Run(
			name,
			func(t *testing.T) {
				o := service_tester.New(t)
				o.Alfa().SeedProject(constant.FixtureProject, "group", "app")
				v := o.SeedDelayed(1, 100*time.Hour)
				change(v)
				state := v.State
				assert.Count(t, 0, o.MergeDelayed())
				assert.String(t, state, v.State)
			},
		)
	}
}

func TestDelayedMergeIgnoresRequestWithoutLabel(t *testing.T) {
	o := service_tester.New(t)
	o.Alfa().SeedProject(constant.FixtureProject, "group", "app")
	v := o.SeedDelayed(1, 100*time.Hour)
	s := o.Service().WithDelayedMerge("other", 0, nil)
	assert.Count(t, 0, s.RefreshStaleRequests(t.Context()))
	assert.Count(t, 0, s.MergeDelayed(t.Context()))
	assert.String(t, "opened", v.State)
}

func TestDelayedMergeFailureLeavesNextRequestItsTurn(t *testing.T) {
	o := service_tester.New(t)
	o.Alfa().SeedProject(constant.FixtureProject, "group", "app")
	unread := o.SeedDelayed(1, 100*time.Hour)
	unread.SHA = "unread"
	unread.HeadPipeline.SHA = "unread"
	second := o.SeedDelayed(2, 100*time.Hour)
	failures := o.MergeDelayed()
	assert.Count(t, 1, failures)
	assert.True(t, not_found.Is(failures[0]))
	assert.String(t, "opened", unread.State)
	assert.String(t, "merged", second.State)
}
