package concern_report

import "github.com/funtimecoding/soil/pkg/service_concern/concern"

func New() *Report {
	return &Report{
		Concerns:  []*concern.Concern{},
		Unchecked: map[string]string{},
	}
}
