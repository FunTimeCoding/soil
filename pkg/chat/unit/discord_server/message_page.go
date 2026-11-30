package discord_server

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors"
	"net/http"
	"slices"
	"strconv"
)

func (s *Server) messagePage(
	w http.ResponseWriter,
	q *http.Request,
) {
	channel := snowflake.MustParse(q.PathValue("channel"))
	limit, e := strconv.Atoi(q.URL.Query().Get("limit"))
	errors.PanicOnError(e)
	after := q.URL.Query().Get("after")
	s.mutex.Lock()
	stored := slices.Clone(s.messages[channel])
	s.mutex.Unlock()
	var page []*messagePayload

	if after == "" {
		page = stored[max(0, len(stored)-limit):]
	} else {
		cursor := snowflake.MustParse(after)

		for _, m := range stored {
			if m.Identifier > cursor && len(page) < limit {
				page = append(page, m)
			}
		}
	}

	slices.Reverse(page)
	answer(w, http.StatusOK, append([]*messagePayload{}, page...))
}
