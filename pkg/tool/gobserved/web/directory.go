package web

import (
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/directory_page"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) directory(
	w http.ResponseWriter,
	q *http.Request,
) {
	if len(s.instances) == 0 {
		s.view.RenderPage(
			w,
			constant.DirectoryTitle,
			webConstant.RootPath,
			html.P(gomponents.Text(constant.NoPrometheus)),
		)

		return
	}

	values := q.URL.Query()
	instance := values.Get(inventoryConstant.InstanceParameter)

	if instance == "" {
		instance = s.instances[0]
	}

	d, e := s.metric.CachedDirectory(q.Context(), instance)

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	page := directory_page.New(
		d,
		values.Get(webConstant.ParameterQuery),
		instance,
		s.instances,
		s.namedGrafana,
	)

	if s.view.IsExtendedRequest(q) {
		s.view.RenderFragment(w, page.Region())

		return
	}

	s.view.RenderPage(
		w,
		constant.DirectoryTitle,
		webConstant.RootPath,
		page.Picker(),
		page.Form(),
		html.Div(html.ID(constant.DirectoryIdentifier), page.Region()),
	)
}
