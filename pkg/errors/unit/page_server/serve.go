package page_server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"strconv"
	"strings"
)

func (s *Server) serve(
	w http.ResponseWriter,
	r *http.Request,
) {
	cursor := r.URL.Query().Get(constant.Cursor)
	s.mutex.Lock()
	s.cursors = append(s.cursors, cursor)
	s.mutex.Unlock()
	index := 0

	if cursor != "" {
		parts := strings.Split(cursor, ":")
		parsed, e := strconv.Atoi(parts[1])

		if e != nil || parsed >= len(s.pages) {
			w.WriteHeader(http.StatusBadRequest)

			return
		}

		index = parsed
	}

	page := fmt.Sprintf("%s%s?&cursor=", s.URL, r.URL.Path)
	w.Header().Set(
		webConstant.LinkHeader,
		fmt.Sprintf(
			`<%s0:0:1>; rel="previous"; results="%t", <%s0:%d:0>; rel="next"; results="%t"`,
			page,
			index > 0,
			page,
			index+1,
			index+1 < len(s.pages),
		),
	)
	w.Header().Set(webConstant.ContentTypeHeader, webConstant.Object)
	_, e := w.Write([]byte(s.pages[index]))
	errors.LogOnError(e)
}
