package workload

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"time"
)

func NewPackage(
	source string,
	kind string,
	scope string,
	name string,
	packageName string,
	version string,
	h host.Host,
	observeTime time.Time,
) *Workload {
	return &Workload{
		Source:      source,
		Kind:        kind,
		Scope:       scope,
		Name:        name,
		Package:     packageName,
		Version:     version,
		Attribution: *attribution.New(&h, observeTime),
	}
}
