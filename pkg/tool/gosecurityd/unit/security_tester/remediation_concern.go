package security_tester

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/remediation_concern"

func (o *Tester) RemediationConcern() *remediation_concern.Service {
	o.t.Helper()

	return remediation_concern.New(
		o.Remediation(),
		o.System(),
		o.Store(),
		o.now,
		"https://security.example",
	)
}
