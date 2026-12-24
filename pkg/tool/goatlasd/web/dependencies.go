package web

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) dependencies(
	w http.ResponseWriter,
	q *http.Request,
) {
	v, e := s.service.Dependencies(q.Context(), dependency_filter.New())
	errors.Panic(e)
	empty := constant.NothingDepends

	if !s.service.CollectsDependencies() {
		empty = constant.NotCollected
	}

	s.view.RenderSummaryPage(
		w,
		constant.DependenciesTitle,
		constant.DependenciesPath,
		[]string{
			component.Counted(
				len(v),
				constant.DependencyWord,
				constant.DependenciesWord,
			),
			fmt.Sprintf(constant.RestingSummary, component.RestingCount(v)),
		},
		html.H1(gomponents.Text(constant.DependenciesTitle)),
		component.DependencyTable(v, true, empty),
	)
}
