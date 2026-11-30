package pull_request

import (
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/google/go-github/v93/github"
)

func New(v *github.PullRequest) *Request {
	create := v.GetCreatedAt().Time
	update := v.GetUpdatedAt().Time

	if update.IsZero() {
		update = create
	}

	return &Request{
		MonitorIdentifier: monitorConstant.GoGitHubPullRequest.Integer64Identifier(
			v.GetID(),
		),
		Name:       v.GetTitle(),
		Repository: v.GetBase().GetRepo().GetFullName(),
		Create:     create,
		Update:     update,
		Raw:        v,
	}
}
