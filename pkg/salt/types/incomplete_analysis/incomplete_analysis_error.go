package incomplete_analysis

import "github.com/funtimecoding/soil/pkg/salt/types/parse_failure"

type IncompleteAnalysisError struct {
	Tree     string
	Failures []*parse_failure.Failure
}
