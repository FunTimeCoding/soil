package salt_server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/types/salt_command_request"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"strings"
)

func (s *Server) serve(
	w http.ResponseWriter,
	r *http.Request,
) {
	path := strings.TrimPrefix(r.URL.Path, webConstant.RootPath)
	c := salt_command_request.New()

	if path == "" {
		decoded, e := command(r)

		if e != nil {
			http.Error(w, e.Error(), http.StatusBadRequest)

			return
		}

		c = decoded
	}

	s.wait(path, c)
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if path == constant.SaltLoginPath {
		s.login(w, r)

		return
	}

	if s.gateway != 0 && s.page != "" {
		w.WriteHeader(s.gateway)
		write(w, s.page)

		return
	}

	if s.gateway != 0 {
		w.WriteHeader(s.gateway)
		write(
			w,
			fmt.Sprintf(
				"<html><head><title>%d %s</title></head><body><center><h1>%d %s</h1></center><hr><center>nginx</center></body></html>",
				s.gateway,
				http.StatusText(s.gateway),
				s.gateway,
				http.StatusText(s.gateway),
			),
		)

		return
	}

	token := r.Header.Get(constant.SaltTokenHeader)
	s.seen = append(s.seen, token)

	if token != s.valid {
		w.WriteHeader(http.StatusUnauthorized)
		write(
			w,
			"<html><p>No permission -- see authorization schemes</p></html>",
		)

		return
	}

	if path == constant.SaltKeysPath {
		write(
			w,
			fmt.Sprintf(
				`{"return":{"minions":["alfa"],"minions_pre":%s}}`,
				notation.Marshal(s.pending),
			),
		)

		return
	}

	if path == "" && len(s.pending) > 0 &&
		c.Function == constant.SaltKeyAccept {
		write(
			w,
			fmt.Sprintf(
				`{"return":[{"data":{"success":true,"return":{"minions":%s}}}]}`,
				notation.Marshal(s.pending),
			),
		)
		s.accepted = append(s.accepted, s.pending...)
		s.pending = []string{}

		return
	}

	if path == "" && len(s.answers) > 0 {
		write(w, fmt.Sprintf(`{"return":[%s]}`, notation.Marshal(s.answers)))

		return
	}

	w.WriteHeader(http.StatusInternalServerError)
	write(w, "<html><p>An unexpected error occurred</p></html>")
}
