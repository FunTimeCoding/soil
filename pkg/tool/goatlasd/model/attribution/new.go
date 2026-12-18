package attribution

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/host"
	"time"
)

func New(
	p *host.Host,
	seenAt time.Time,
) *Attribution {
	result := &Attribution{SeenAt: seenAt}

	if p == nil {
		return result
	}

	result.HostKind = p.Kind
	result.HostIdentifier = p.Identifier
	result.HostName = p.Name

	return result
}
