package web

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"github.com/funtimecoding/soil/pkg/web/subscription"
	"maragu.dev/gomponents/html"
	"net/http"
	"net/url"
	"time"
)

func (s *Server) alertDetail(
	w http.ResponseWriter,
	r *http.Request,
) {
	fingerprint := r.PathValue(constant.FingerprintParameter)
	o := s.overview.Current()
	title := constant.OverviewTitle

	if a, _ := o.FindAlert(fingerprint); a != nil {
		title = a.Name
	}

	s.view.RenderLivePage(
		w,
		title,
		alert_page.DetailPath(fingerprint),
		join.Ampersand(
			[]string{
				subscription.Query(constant.AlertDetailEvent),
				key_value.Equals(
					constant.FingerprintParameter,
					url.QueryEscape(fingerprint),
				),
			},
		),
		html.Div(
			extended.StreamSwap(constant.AlertDetailEvent),
			alert_page.Detail(
				o,
				fingerprint,
				s.graphLink(o, fingerprint),
				time.Now(),
			),
		),
		alert_page.ChartRegion(fingerprint),
		alert_page.LogRegion(fingerprint),
		alert_page.HistoryRegion(fingerprint),
	)
}
