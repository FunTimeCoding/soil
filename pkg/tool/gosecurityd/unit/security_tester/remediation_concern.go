package security_tester

import (
	"github.com/funtimecoding/soil/pkg/service_concern/start_time_store"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/remediation_concern"
)

func (o *Tester) RemediationConcern() *remediation_concern.Service {
	o.t.Helper()

	return remediation_concern.New(
		o.Remediation(),
		o.System(),
		start_time_store.New(o.mapper()),
		o.now,
		"https://security.example",
	)
}
