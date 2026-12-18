package workload

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/host"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"time"
)

func NewPackage(
	source string,
	kind string,
	scope string,
	name string,
	packageName string,
	version string,
	p *host.Host,
	seenAt time.Time,
) *Workload {
	return &Workload{
		Source:      source,
		Kind:        kind,
		Scope:       scope,
		Name:        name,
		Package:     packageName,
		Version:     version,
		Attribution: *attribution.New(p, seenAt),
	}
}
