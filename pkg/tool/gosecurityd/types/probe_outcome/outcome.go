package probe_outcome

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_result"

type Outcome struct {
	Host    string
	Result  string
	Detail  string
	Summary *system_result.Summary
	Failure error
}
