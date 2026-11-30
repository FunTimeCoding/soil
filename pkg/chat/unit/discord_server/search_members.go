package discord_server

import (
	"github.com/disgoorg/snowflake/v2"
	"net/http"
	"strings"
)

func (s *Server) searchMembers(
	w http.ResponseWriter,
	q *http.Request,
) {
	guild := snowflake.MustParse(q.PathValue("guild"))
	query := q.URL.Query().Get("query")
	s.mutex.Lock()
	result := []*memberPayload{}

	for _, m := range s.members[guild] {
		if strings.HasPrefix(m.User.Username, query) {
			result = append(result, m)
		}
	}

	s.mutex.Unlock()
	answer(w, http.StatusOK, result)
}
