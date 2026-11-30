package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/base"
	"testing"
)

func TestMergeMergeRequestAtReviewedSha(t *testing.T) {
	s := base.New(t)
	s.Alfa().SeedProject(7, "group", "app")
	v := s.SeedWatched()
	result := s.Tools().MustCallTool(
		constant.MergeMergeRequest,
		map[string]any{
			"project":       "group/app",
			"merge_request": 3,
			"sha":           v.SHA,
		},
	)
	assert.StringContains(t, `"State": "merged"`, result)
	assert.String(t, "merged", v.State)
	assert.String(t, "mockuser", v.MergeUser.Username)
}

func TestMergeMergeRequestRefusesMovedHead(t *testing.T) {
	s := base.New(t)
	s.Alfa().SeedProject(7, "group", "app")
	v := s.SeedWatched()
	assert.StringContains(
		t,
		"SHA does not match HEAD of source branch",
		s.Tools().MustCallToolError(
			constant.MergeMergeRequest,
			map[string]any{
				"project":       "group/app",
				"merge_request": 3,
				"sha":           "cccc3333dddd4444",
			},
		),
	)
	assert.String(t, "opened", v.State)
}

func TestMergeMergeRequestRefusesUnmergeable(t *testing.T) {
	s := base.New(t)
	s.Alfa().SeedProject(7, "group", "app")
	v := s.SeedWatched()
	v.DetailedMergeStatus = "not_approved"
	assert.StringContains(
		t,
		"merge refused, see detailed_merge_status: not_approved",
		s.Tools().MustCallToolError(
			constant.MergeMergeRequest,
			map[string]any{
				"project":       "group/app",
				"merge_request": 3,
				"sha":           v.SHA,
			},
		),
	)
	assert.String(t, "opened", v.State)
}

func TestMergeMergeRequestRequiresSha(t *testing.T) {
	s := base.New(t)
	s.Alfa().SeedProject(7, "group", "app")
	v := s.SeedWatched()
	assert.StringContains(
		t,
		"sha is required",
		s.Tools().MustCallToolError(
			constant.MergeMergeRequest,
			map[string]any{
				"project":       "group/app",
				"merge_request": 3,
				"sha":           "",
			},
		),
	)
	assert.String(t, "opened", v.State)
}
