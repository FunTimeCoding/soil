package web

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/session_page"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/usage_page"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/subscription"
	"maragu.dev/gomponents"
	"net/http"
)

func (s *Server) live() http.HandlerFunc {
	return layout.HandleRequestServerSideEvent(
		s.notifier,
		func(
			w http.ResponseWriter,
			f http.Flusher,
			q *http.Request,
			_ *stream_event.Event,
		) {
			subs := subscription.Parse(q)

			if subs.Has(constant.EventSummary) {
				s.pushSummary(q.Context(), w)
			}

			if subs.Has(constant.Usage) {
				layout.PushEvent(
					w,
					constant.UsageChart,
					usage_page.Chart(s.usage.UsageWindow(q.Context())),
				)
			}

			if subs.Has(constant.Roster) {
				s.pushRoster(q.Context(), w)
			}

			if subs.Has(constant.Activity) {
				s.push(
					w,
					constant.Activity,
					func() (gomponents.Node, error) {
						return s.activity(q.Context(), nil)
					},
				)
			}

			for _, sort := range []string{constant.Seeds, constant.SeedsRecent} {
				if subs.Has(sort) {
					s.push(
						w,
						sort,
						func() (gomponents.Node, error) {
							return s.seedTable(
								q.Context(),
								sort == constant.SeedsRecent,
							)
						},
					)
				}
			}

			if subs.Has(constant.DecisionSessionsEvent) {
				s.push(
					w,
					constant.DecisionSessionsEvent,
					func() (gomponents.Node, error) {
						return s.decisionSessionList(q.Context())
					},
				)
			}

			if subs.Has(constant.DecisionCountersEvent) {
				s.push(
					w,
					constant.DecisionCountersEvent,
					func() (gomponents.Node, error) {
						return s.decisionCounterTable(q.Context())
					},
				)
			}

			if name := q.URL.Query().Get(constant.SessionParameter); subs.Has(constant.DecisionsEvent) && name != "" {
				decisions, e := s.decisions.Decisions(q.Context(), name)

				if e != nil {
					s.reporter.CaptureException(e)
				} else {
					pushDecisions(w, decisions)
				}
			}

			identifier := q.URL.Query().Get(constant.EventSession)

			if subs.Has(constant.Pulse) && identifier != "" {
				pulses, e := s.message.SessionPulses(q.Context(), identifier)

				if e != nil {
					s.reporter.CaptureException(e)
				} else {
					layout.PushEvent(
						w,
						constant.Pulse,
						session_page.Pulses(pulses),
					)
				}
			}

			f.Flush()
		},
	)
}
