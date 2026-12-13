package web

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"github.com/funtimecoding/soil/pkg/web/subscription"
	"maragu.dev/gomponents/html"
	"net/http"
	"time"
)

func (s *Server) alert(
	w http.ResponseWriter,
	_ *http.Request,
) {
	o := s.overview.Current()
	now := time.Now()
	s.view.RenderSummaryLivePage(
		w,
		constant.OverviewTitle,
		webConstant.RootPath,
		subscription.Query(
			constant.ActiveAlertsEvent,
			constant.PendingAlertsEvent,
			constant.SilencesEvent,
			constant.SuppressedAlertsEvent,
			constant.SummaryEvent,
		),
		alert_page.Summary(o),
		html.Div(
			extended.StreamSwap(constant.ActiveAlertsEvent),
			alert_page.Active(o, now),
		),
		html.Div(
			extended.StreamSwap(constant.PendingAlertsEvent),
			alert_page.Pending(o),
		),
		html.Div(
			extended.StreamSwap(constant.SilencesEvent),
			alert_page.Silences(o),
		),
		html.Div(
			extended.StreamSwap(constant.SuppressedAlertsEvent),
			alert_page.Folded(o, now),
		),
	)
}
