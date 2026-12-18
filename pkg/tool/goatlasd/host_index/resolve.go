package host_index

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/host"
	"strings"
)

func (s *Index) Resolve(name string) (*host.Host, bool) {
	result, okay := s.name[strings.ToLower(name)]

	return result, okay
}
