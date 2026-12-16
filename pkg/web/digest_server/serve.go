package digest_server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (s *Server) serve(
	w http.ResponseWriter,
	q *http.Request,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.requests++

	if !s.valid(q) {
		s.challenges++
		w.Header().Set(
			constant.ChallengeHeader,
			fmt.Sprintf(
				constant.DigestChallengeFormat,
				constant.DigestFixtureRealm,
				s.nonce,
				constant.DigestFixtureOpaque,
			),
		)
		w.WriteHeader(http.StatusUnauthorized)

		return
	}

	writer.Print(w, "%s", constant.DigestFixtureAnswer)
}
