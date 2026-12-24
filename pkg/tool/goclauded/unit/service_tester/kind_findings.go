package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/finding"
)

func (o *Tester) KindFindings(kind string) []*finding.Finding {
	o.t.Helper()
	all, e := o.Roster.Findings(o.t.Context())
	assert.NoError(o.t, e)
	var result []*finding.Finding

	for _, i := range all {
		if i.Kind == kind {
			result = append(result, i)
		}
	}

	return result
}
