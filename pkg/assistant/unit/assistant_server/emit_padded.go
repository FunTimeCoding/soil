package assistant_server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"strings"
)

func (s *Server) EmitPadded(
	kind string,
	size int,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	errors.Panic(
		say(
			s.t.Context(),
			s.socket,
			fmt.Sprintf(
				`{"id":%d,"type":"event","event":{"event_type":%q,"data":{"padding":%q}}}`,
				s.identifier,
				kind,
				strings.Repeat("a", size),
			),
		),
	)
}
