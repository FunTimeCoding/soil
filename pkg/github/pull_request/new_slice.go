package pull_request

import "github.com/google/go-github/v93/github"

func NewSlice(v []*github.PullRequest) []*Request {
	var result []*Request

	for _, p := range v {
		result = append(result, New(p))
	}

	return result
}
