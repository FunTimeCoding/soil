package host_index

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"strings"
)

func (s *Index) Add(
	p *host.Host,
	primary string,
) {
	s.name[strings.ToLower(p.Name)] = p

	if primary == "" {
		return
	}

	s.address[bareAddress(primary)] = p
}
