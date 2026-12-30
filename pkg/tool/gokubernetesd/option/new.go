package option

import "time"

func New() *Server {
	return &Server{Clock: time.Now}
}
