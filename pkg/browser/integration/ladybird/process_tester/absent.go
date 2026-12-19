package process_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
	"net"
	"path/filepath"
)

func (p *Tester) Absent(address string) bool {
	p.t.Helper()
	_, port, e := net.SplitHostPort(address)

	if e != nil {
		p.t.Fatalf("address %q: %v", address, e)
	}

	r := run.New().NoPanic()
	r.Start(
		p.t.Context(),
		"pgrep",
		"-f",
		fmt.Sprintf(
			"%s .*--port %s( |$)",
			filepath.Base(constant.LadybirdDriverPath),
			port,
		),
	)

	return r.Error != nil
}
