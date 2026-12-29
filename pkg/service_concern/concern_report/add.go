package concern_report

import "github.com/funtimecoding/soil/pkg/service_concern/concern"

func (r *Report) Add(c *concern.Concern) {
	r.Concerns = append(r.Concerns, c)
}
