package service_tester

import "github.com/funtimecoding/soil/pkg/browser/chromium/protocol/mock_protocol"

func (o *Tester) SeedPage(
	identifier string,
	ready string,
) {
	o.t.Helper()
	p := mock_protocol.New()
	p.SetEvaluation(ready)
	o.Chromium.SetPage(identifier, p)
}
