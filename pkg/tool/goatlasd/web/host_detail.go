package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/host_page"
	"net/http"
)

func (s *Server) hostDetail(
	w http.ResponseWriter,
	r *http.Request,
) {
	kind := component.HostKind(r.PathValue(constant.KindParameter))
	name := r.PathValue(constant.NameParameter)

	if kind == "" {
		s.view.RenderPage(w, name, constant.HostsPath, host_page.Unknown())

		return
	}

	placements, e := s.service.HostWorkloads(kind, name)
	errors.PanicOnError(e)
	sightings, f := s.service.HostLeases(kind, name)
	errors.PanicOnError(f)
	dialed, g := s.service.HostDependencies(kind, name)
	errors.PanicOnError(g)
	s.view.RenderSummaryPage(
		w,
		name,
		component.HostLocator(kind, name),
		host_page.Summary(kind, len(placements), len(sightings)),
		host_page.Detail(name, placements, sightings, dialed),
	)
}
