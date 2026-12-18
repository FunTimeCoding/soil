package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/workload_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) workloads(
	w http.ResponseWriter,
	r *http.Request,
) {
	name := r.URL.Query().Get(constant.SearchParameter)
	v, e := s.service.SearchWorkloads(name)
	errors.PanicOnError(e)
	s.view.RenderSummaryPage(
		w,
		constant.WorkloadsTitle,
		constant.WorkloadsPath,
		[]string{
			component.Counted(
				len(v),
				constant.WorkloadWord,
				constant.WorkloadsWord,
			),
		},
		html.H1(gomponents.Text(constant.WorkloadsTitle)),
		workload_page.Search(name),
		component.WorkloadTable(v, true, constant.NothingMatched),
	)
}
