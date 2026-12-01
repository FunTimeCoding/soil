package web

import (
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/web/channel_page"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) root(
	w http.ResponseWriter,
	q *http.Request,
) {
	guilds, e := s.service.Guilds(q.Context())

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	if len(guilds) == 0 {
		s.view.RenderPage(
			w,
			constant.ChannelTitle,
			webConstant.RootPath,
			html.P(gomponents.Text(constant.EmptyGuilds)),
		)

		return
	}

	http.Redirect(
		w,
		q,
		channel_page.GuildPath(guilds[0].ID),
		http.StatusSeeOther,
	)
}
