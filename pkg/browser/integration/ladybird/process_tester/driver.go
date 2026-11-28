package process_tester

import (
	"fmt"
	"net"
)

func (p *Tester) Driver(address string) int {
	p.t.Helper()
	_, port, e := net.SplitHostPort(address)

	if e != nil {
		p.t.Fatalf("address %q: %v", address, e)
	}

	return p.find(fmt.Sprintf("MacOS/WebDriver .*--port %s( |$)", port))
}
