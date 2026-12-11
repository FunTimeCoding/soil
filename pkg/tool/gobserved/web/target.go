package web

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/directory_page"
	"net/http"
)

func (s *Server) target(
	w http.ResponseWriter,
	q *http.Request,
) {
	if len(s.instances) == 0 {
		s.view.Answer(
			w,
			q,
			s.reporter,
			not_found.Format("no instance has a prometheus"),
		)

		return
	}

	values := q.URL.Query()
	instance := s.instance(values)
	d, e := s.metric.CachedDirectory(q.Context(), instance)

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	job := values.Get(constant.JobParameter)
	namespace := values.Get(constant.NamespaceParameter)
	t := d.Target(job, namespace)

	if t == nil {
		s.view.Answer(
			w,
			q,
			s.reporter,
			not_found.Format("target %s in %s not found", job, namespace),
		)

		return
	}

	s.view.RenderFragment(
		w,
		directory_page.New(d, "", instance, s.instances, s.namedGrafana).
			Table(t),
	)
}
