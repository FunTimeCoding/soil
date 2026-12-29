package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/raid_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) raidDetail(
	w http.ResponseWriter,
	r *http.Request,
) {
	identifier, e := raidIdentifier(r)

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	v, f := s.service.Raid(r.Context(), identifier)

	if f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	report, g := s.service.RaidReport(r.Context(), v)

	if g != nil {
		s.view.Answer(w, r, s.reporter, g)

		return
	}

	fights, h := s.service.RaidFights(r.Context(), int(identifier))

	if h != nil {
		s.view.Answer(w, r, s.reporter, h)

		return
	}

	players, i := s.service.RaidPlayerStats(r.Context(), int(identifier))

	if i != nil {
		s.view.Answer(w, r, s.reporter, i)

		return
	}

	s.view.RenderPage(
		w,
		v.Name,
		constant.RaidsPath,
		html.H1(gomponents.Text(v.Name)),
		html.P(gomponents.Textf("%d fights", len(fights))),
		raid_page.Report(v, report),
		raid_page.Detail(players),
	)
}
