package callback

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"time"
)

func (s *Server) WaitCallback(x context.Context) string {
	if s.verbose {
		console.Line("Wait for callback")
	}

	select {
	case code := <-s.callbackCh:
		return code
	case e := <-s.errorCh:
		errors.Panic(e)
	case <-x.Done():
		errors.Panic(x.Err())
	case <-time.After(5 * time.Minute):
		errors.Panic(timeout.Format("callback timeout"))
	}

	return ""
}
