package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/summary_option"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/web/summary_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) heatmap(
	w http.ResponseWriter,
	r *http.Request,
) {
	q := r.URL.Query()
	window := q.Get(constant.WindowParameter)

	if window == "" {
		window = constant.DefaultWindow
	}

	dimension := q.Get(constant.DimensionParameter)

	if dimension == "" {
		dimension = constant.Tool
	}

	o := summary_option.New()
	o.Span = windowSpan(window)
	o.Dimension = dimension
	rows, e := s.service.Summary(r.Context(), o)
	errors.Panic(e)
	s.view.RenderPage(
		w,
		"",
		constant.HeatmapPath,
		html.H3(gomponents.Text(constant.HeatmapTitle)),
		summary_page.Selectors(window, dimension),
		summary_page.Table(rows, dimension),
	)
}
