package identity_server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/microsoft/constant"
	"github.com/google/uuid"
	"net/http"
	"net/url"
	"time"
)

func (s *Server) authorize(
	w http.ResponseWriter,
	r *http.Request,
) {
	q := r.URL.Query()
	client := q.Get("client_id")
	redirect := q.Get("redirect_uri")
	s.lock.Lock()
	defer s.lock.Unlock()
	registration, okay := s.registrations[client]

	if !okay {
		http.Error(
			w,
			fmt.Sprintf(
				"AADSTS%d: Application with identifier '%s' was not found in the directory.",
				constant.UnknownApplicationCode,
				client,
			),
			http.StatusBadRequest,
		)

		return
	}

	if redirect != registration.Redirect {
		http.Error(
			w,
			fmt.Sprintf(
				"AADSTS%d: The redirect URI '%s' specified in the request does not match the redirect URIs configured for the application '%s'.",
				constant.RedirectMismatchCode,
				redirect,
				client,
			),
			http.StatusBadRequest,
		)

		return
	}

	code := uuid.New().String()
	s.grants[code] = &grant{
		client:    client,
		redirect:  redirect,
		challenge: q.Get("code_challenge"),
		nonce:     q.Get("nonce"),
		scope:     q.Get("scope"),
		issued:    time.Now(),
	}
	back, e := url.Parse(redirect)

	if e != nil {
		http.Error(w, e.Error(), http.StatusBadRequest)

		return
	}

	v := back.Query()
	v.Set("code", code)
	v.Set("state", q.Get("state"))
	v.Set("session_state", uuid.New().String())
	back.RawQuery = v.Encode()
	http.Redirect(w, r, back.String(), http.StatusFound)
}
