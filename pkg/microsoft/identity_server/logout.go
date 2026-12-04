package identity_server

import "net/http"

func (s *Server) logout(
	w http.ResponseWriter,
	r *http.Request,
) {
	if back := r.URL.Query().Get("post_logout_redirect_uri"); back != "" {
		http.Redirect(w, r, back, http.StatusFound)

		return
	}

	w.WriteHeader(http.StatusOK)
}
