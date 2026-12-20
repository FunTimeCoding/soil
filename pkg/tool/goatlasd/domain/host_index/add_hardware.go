package host_index

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"strings"
)

func (s *Index) AddHardware(
	address string,
	p *host.Host,
) {
	s.hardware[strings.ToLower(address)] = p
}
