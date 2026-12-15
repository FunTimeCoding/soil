package server

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func clientError(e error) *server.Error {
	result := &server.Error{Error: e.Error()}

	if c := classify.Carried(e); c != "" {
		result.Class = &c
	}

	return result
}
