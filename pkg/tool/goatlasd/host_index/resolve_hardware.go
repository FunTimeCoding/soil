package host_index

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/host"
	"strings"
)

func (s *Index) ResolveHardware(address string) (*host.Host, bool) {
	result, okay := s.hardware[strings.ToLower(address)]

	return result, okay
}
