package service

import (
	gitlabConstant "github.com/funtimecoding/soil/pkg/gitlab/constant"
	"gitlab.com/gitlab-org/api/client-go/v3"
	"slices"
)

func (s *Service) mergeReady(v *gitlab.MergeRequest) bool {
	return v.State == gitlabConstant.OpenedState &&
		!v.Draft &&
		slices.Contains(v.Labels, s.mergeLabel) &&
		v.DetailedMergeStatus == gitlabConstant.MergeableStatus &&
		v.HeadPipeline != nil &&
		v.HeadPipeline.SHA == v.SHA &&
		v.HeadPipeline.Status == gitlabConstant.JobSuccess
}
