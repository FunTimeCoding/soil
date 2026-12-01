package response

func NewIssue(key string) *Issue {
	return &Issue{Key: key}
}
