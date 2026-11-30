package pull_request

import (
	"github.com/google/go-github/v93/github"
	"time"
)

type Request struct {
	MonitorIdentifier string
	Name              string
	Repository        string
	Create            time.Time
	Update            time.Time
	Raw               *github.PullRequest
}
