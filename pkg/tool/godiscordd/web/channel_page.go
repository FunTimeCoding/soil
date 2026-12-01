package web

import (
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/web/channel_page"
	"net/http"
)

func (s *Server) channelPage(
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

	v, g := s.service.ChannelView(q.Context(), guild, channel)

	if g != nil {
		s.view.Answer(w, q, s.reporter, g)

		return
	}

	s.view.RenderFullWindowPage(
		w,
		constant.ChannelTitle,
		channel_page.ChannelPath(guild, channel),
		channel_page.New(v).Node(),
	)
}
