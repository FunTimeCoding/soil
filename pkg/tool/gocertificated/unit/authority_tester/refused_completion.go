package authority_tester

import "github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"

type RefusedCompletion struct {
	Change func(*issue_request.Request)
	Reason string
}
