package service_tester

import (
	"fmt"
	gitlabConstant "github.com/funtimecoding/soil/pkg/gitlab/constant"
	"github.com/funtimecoding/soil/pkg/gitlab/merge_request"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"gitlab.com/gitlab-org/api/client-go/v3"
	"time"
)

func (o *Tester) SeedDelayed(
	identifier int64,
	age time.Duration,
) *gitlab.MergeRequest {
	o.t.Helper()
	sha := fmt.Sprintf("sha%d", identifier)
	created := time.Now().AddDate(0, 0, -20)
	v := gitlab.BasicMergeRequest{
		ProjectID:           constant.FixtureProject,
		IID:                 identifier,
		Title:               fmt.Sprintf("bump %d", identifier),
		State:               gitlabConstant.OpenedState,
		Labels:              gitlab.Labels{constant.FixtureMergeLabel},
		DetailedMergeStatus: gitlabConstant.MergeableStatus,
		SHA:                 sha,
		CreatedAt:           &created,
	}
	result := &gitlab.MergeRequest{
		BasicMergeRequest: v,
		HeadPipeline: &gitlab.Pipeline{
			SHA:    sha,
			Status: gitlabConstant.JobSuccess,
		},
	}
	o.Alfa().AddRequest(merge_request.New(&v))
	o.Alfa().SeedDetail(result)
	o.Alfa().SeedCommit(sha, time.Now().Add(-age))

	return result
}
