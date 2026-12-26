package job

import "github.com/google/go-github/v94/github"

func New(v *github.WorkflowJob) *Job {
	return &Job{
		Identifier: v.GetID(),
		Name:       v.GetName(),
		Status:     v.GetStatus(),
		Conclusion: v.GetConclusion(),
		Hash:       v.GetHeadSHA(),
		CreateTime: v.CreatedAt.Time,
		Raw:        v,
	}
}
