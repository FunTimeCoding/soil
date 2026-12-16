package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/probe_outcome"
)

func ProbeResult(v []*probe_outcome.Outcome) server.ProbeResult {
	result := server.ProbeResult{Hosts: []server.ProbeOutcome{}}

	for _, o := range v {
		result.Hosts = append(result.Hosts, ProbeOutcome(o))
	}

	return result
}
