package workflow

import (
	"github.com/google/go-github/v93/github"
	"time"
)

type Workflow struct {
	Identifier int64
	Name       string
	State      string
	CreateTime time.Time
	Raw        *github.Workflow
}
