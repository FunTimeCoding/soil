package process_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"net"
	"path/filepath"
)

func (p *Tester) Driver(address string) int {
	p.t.Helper()
	_, port, e := net.SplitHostPort(address)

	if e != nil {
		p.t.Fatalf("address %q: %v", address, e)
	}

	return p.find(
		fmt.Sprintf(
			"%s .*--port %s( |$)",
			filepath.Base(constant.LadybirdDriverPath),
			port,
		),
	)
}
