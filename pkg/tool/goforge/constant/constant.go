package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"goforge",
	"Forge checks: GitHub jobs and pull requests, GitLab jobs",
	"goforge <forge> <command> [flags]",
)

const (
	GitHubUsage      = "github"
	GitLabUsage      = "gitlab"
	JobUsage         = "job"
	PullRequestUsage = "pull-request"
)

const CopyableUsage = "Disable OSC8 links and add a copyable link instead"
