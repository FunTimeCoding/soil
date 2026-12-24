package merge_request_filter

import "time"

type Filter struct {
	Project      int64
	Limit        int
	Offset       int
	State        string
	Order        string
	UpdateStart  *time.Time
	Author       string
	Reviewer     string
	Assignee     string
	SourceBranch string
	TargetBranch string
	Search       string
	Draft        *bool
}
