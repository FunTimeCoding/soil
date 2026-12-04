package incomplete_analysis

import "github.com/funtimecoding/soil/pkg/salt/types/parse_failure"

func New(failures []*parse_failure.Failure) *IncompleteAnalysisError {
	return &IncompleteAnalysisError{Failures: failures}
}
