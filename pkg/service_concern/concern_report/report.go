package concern_report

import "github.com/funtimecoding/soil/pkg/service_concern/concern"

type Report struct {
	Page      string             `json:"page,omitempty"`
	Concerns  []*concern.Concern `json:"concerns"`
	Unchecked map[string]string  `json:"unchecked"`
}
