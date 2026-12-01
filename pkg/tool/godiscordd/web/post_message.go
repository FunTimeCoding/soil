package web

import (
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/web/channel_page"
	"net/http"
	"strings"
	"time"
)

func (s *Server) postMessage(
	w http.ResponseWriter,
	q *http.Request,
) {
	guild, e := pathIdentifier(q, constant.GuildParameter)

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	channel, f := pathIdentifier(q, constant.ChannelParameter)

	if f != nil {
		s.view.Answer(w, q, s.reporter, f)

		return
	}

	if text := strings.TrimSpace(q.FormValue(constant.MessageField)); text != "" {
		if _, g := s.service.Post(q.Context(), channel, text); g != nil {
			s.view.Answer(w, q, s.reporter, g)

			return
		}
	}

	if !s.view.IsExtendedRequest(q) {
		http.Redirect(
			w,
			q,
			channel_page.ChannelPath(guild, channel),
			http.StatusSeeOther,
		)

		return
	}

	messages, _, h := s.service.History(
		q.Context(),
		channel,
		time.Time{},
		constant.WebHistoryLimit,
	)

	if h != nil {
		s.view.Answer(w, q, s.reporter, h)

		return
	}

	s.view.RenderFragment(w, channel_page.MessageList(messages))
}
