package web

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/subscription"
	"net/http"
	"time"
)

func (s *Server) event() http.HandlerFunc {
	return layout.HandleRequestServerSideEvent(
		s.notifier,
		func(
			w http.ResponseWriter,
			f http.Flusher,
			r *http.Request,
			_ *stream_event.Event,
		) {
			subs := subscription.Parse(r)
			o := s.overview.Current()
			now := time.Now()

			if subs.Has(constant.SummaryEvent) {
				layout.PushEvent(
					w,
					webConstant.LayoutSummaryStrip,
					layout.SummaryStripContent(alert_page.Summary(o)),
				)
			}

			if subs.Has(constant.ActiveAlertsEvent) {
				layout.PushEvent(
					w,
					constant.ActiveAlertsEvent,
					alert_page.Active(o, now),
				)
			}

			if subs.Has(constant.PendingAlertsEvent) {
				layout.PushEvent(
					w,
					constant.PendingAlertsEvent,
					alert_page.Pending(o),
				)
			}

			if subs.Has(constant.SilencesEvent) {
				layout.PushEvent(
					w,
					constant.SilencesEvent,
					alert_page.Silences(o),
				)
			}

			if subs.Has(constant.AlertDetailEvent) {
				fingerprint := r.URL.Query().Get(constant.FingerprintParameter)
				layout.PushEvent(
					w,
					constant.AlertDetailEvent,
					alert_page.Detail(
						o,
						fingerprint,
						s.graphLink(o, fingerprint),
						now,
					),
				)
			}

			if subs.Has(constant.SuppressedAlertsEvent) {
				layout.PushEvent(
					w,
					constant.SuppressedAlertsEvent,
					alert_page.Folded(o, now),
				)
			}

			f.Flush()
		},
	)
}
