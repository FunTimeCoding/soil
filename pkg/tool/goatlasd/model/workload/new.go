package workload

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/host"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"time"
)

func New(
	source string,
	kind string,
	scope string,
	name string,
	p *host.Host,
	seenAt time.Time,
) *Workload {
	return &Workload{
		Source:      source,
		Kind:        kind,
		Scope:       scope,
		Name:        name,
		Attribution: *attribution.New(p, seenAt),
	}
}
