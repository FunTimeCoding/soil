package workload

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"time"
)

func New(
	source string,
	kind string,
	scope string,
	name string,
	h host.Host,
	observeTime time.Time,
) *Workload {
	return &Workload{
		Source:      source,
		Kind:        kind,
		Scope:       scope,
		Name:        name,
		Attribution: *attribution.New(&h, observeTime),
	}
}
