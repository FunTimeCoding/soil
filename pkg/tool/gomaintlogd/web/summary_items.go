package web

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Server) summaryItems(x context.Context) []string {
	count, e := s.service.Count(x)
	errors.Panic(e)

	return []string{fmt.Sprintf("%d entries", count)}
}
