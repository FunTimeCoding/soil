package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/probe_outcome"
)

func ProbeOutcome(o *probe_outcome.Outcome) server.ProbeOutcome {
	result := server.ProbeOutcome{
		Host:   o.Host,
		Result: server.ProbeOutcomeResult(o.Result),
	}

	if o.Detail != "" {
		result.Detail = &o.Detail
	}

	if o.Summary != nil {
		result.System = SystemSummary(o.Summary)
	}

	return result
}
