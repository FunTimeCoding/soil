package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/raid_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
	"strconv"
)

func (s *Server) raidDetail(
	w http.ResponseWriter,
	r *http.Request,
) {
	identifier, e := strconv.Atoi(r.PathValue(constant.IdentifierParameter))
	errors.Panic(e)
	fights, f := s.service.RaidFights(r.Context(), identifier)

	if f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	players, g := s.service.RaidPlayerStats(r.Context(), identifier)

	if g != nil {
		s.view.Answer(w, r, s.reporter, g)

		return
	}

	s.view.RenderPage(
		w,
		"Raid",
		constant.RaidsPath,
		html.H1(gomponents.Textf("Raid - %d fights", len(fights))),
		raid_page.Detail(players),
	)
}
