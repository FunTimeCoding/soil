package stream

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
	"net/http"
)

func (s *Stream) Open(x context.Context) error {
	q := request.Absolute(s.locator).WithContext(x)

	if s.last != "" {
		q.WithHeader(webConstant.LastEventHeader, s.last)
	}

	r, e := s.requester.Exchange(q)

	if e != nil {
		return e
	}

	if r.StatusCode != http.StatusOK {
		defer errors.LogClose(r.Body)
		b, f := io.ReadAll(r.Body)

		if f != nil {
			return f
		}

		return refusal.New(constant.StreamOperation, r, b)
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.body = r.Body

	return nil
}
