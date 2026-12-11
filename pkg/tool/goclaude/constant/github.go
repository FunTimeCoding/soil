package constant

import "regexp"

const (
	GitHubCommand          = "gh"
	GitHubRequestCommand   = "api"
	GitHubGraphEndpoint    = "graphql"
	GitHubWriteReason      = "gh api %s can send a request that writes"
	GitHubGraphReason      = "gh api graphql can run a mutation"
	GitHubUnreadableReason = "gh api with an argument from an expansion or xargs input could send a request that writes"
)

var (
	GitHubWritingOptions = []string{
		"-X",
		"--method",
		"-f",
		"-F",
		"--field",
		"--raw-field",
		"--input",
	}
	GitHubInvocation = regexp.MustCompile(`(^|[|&;(\s])gh\s+api(\s|$)`)
)
