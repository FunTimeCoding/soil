package web

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"

func (s *Server) graphLink(
	o *overview.Overview,
	fingerprint string,
) string {
	r := o.RuleOf(fingerprint)

	if r == nil {
		return ""
	}

	_, instance := o.FindAlert(fingerprint)
	result, e := s.metric.GraphLink(instance, r.Query)

	if e != nil {
		return ""
	}

	return result
}
