package workflow

import "github.com/google/go-github/v94/github"

func New(v *github.Workflow) *Workflow {
	return &Workflow{
		Identifier: v.GetID(),
		Name:       v.GetName(),
		State:      v.GetState(),
		CreateTime: v.CreatedAt.Time,
		Raw:        v,
	}
}
