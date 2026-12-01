package web

import (
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/web/channel_page"
	"net/http"
)

func (s *Server) guildPage(
	w http.ResponseWriter,
	q *http.Request,
) {
	guild, e := pathIdentifier(q, constant.GuildParameter)

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	v, f := s.service.GuildView(q.Context(), guild)

	if f != nil {
		s.view.Answer(w, q, s.reporter, f)

		return
	}

	s.view.RenderFullWindowPage(
		w,
		constant.ChannelTitle,
		channel_page.GuildPath(guild),
		channel_page.New(v).Node(),
	)
}
