package host_index

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"strings"
)

func (s *Index) add(
	p *host.Host,
	primary *string,
) {
	s.name[strings.ToLower(p.Name)] = p

	if primary == nil || *primary == "" {
		return
	}

	s.address[strings.SplitN(*primary, "/", 2)[0]] = p
}
