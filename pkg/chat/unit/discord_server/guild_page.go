package discord_server

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
	"net/http"
	"strconv"
)

func (s *Server) guildPage(
	w http.ResponseWriter,
	q *http.Request,
) {
	after := q.URL.Query().Get("after")
	limit, e := strconv.Atoi(q.URL.Query().Get("limit"))
	errors.PanicOnError(e)
	var cursor snowflake.ID

	if after != "" {
		cursor = snowflake.MustParse(after)
	}

	s.mutex.Lock()
	s.afters = append(s.afters, after)
	page := []*guildPayload{}

	for _, g := range s.guilds {
		if g.Identifier > cursor && len(page) < limit {
			page = append(page, g)
		}
	}

	s.mutex.Unlock()
	answer(w, http.StatusOK, page)
}
