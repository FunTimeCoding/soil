package console_tester

import "github.com/funtimecoding/soil/pkg/tool/goclaude"

func (o *Tester) RegisterReserved(
	session string,
	callsign string,
) string {
	o.t.Helper()

	return goclaude.RunRegister(o.client, session, callsign)
}
