package service_tester

import "github.com/funtimecoding/soil/pkg/browser/chromium/protocol/mock_protocol"

func (o *Tester) SeedFailingPage(
	identifier string,
	e error,
) {
	o.t.Helper()
	p := mock_protocol.New()
	p.SetFailure(e)
	o.Chromium.SetPage(identifier, p)
}
