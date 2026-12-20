package use

import (
	"example/pkg/server"
	"example/pkg/worker"
)

func Serve(s *server.Server) worker.Worker {
	return s
}
