package process_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/run"
	"net"
)

func (p *Tester) Absent(address string) bool {
	p.t.Helper()
	_, port, e := net.SplitHostPort(address)

	if e != nil {
		p.t.Fatalf("address %q: %v", address, e)
	}

	r := run.New().NoPanic()
	r.Start(
		"pgrep",
		"-f",
		fmt.Sprintf("MacOS/WebDriver .*--port %s( |$)", port),
	)

	return r.Error != nil
}
