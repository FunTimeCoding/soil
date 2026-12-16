package service_tester

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"path/filepath"
)

func (o *Tester) MatchNoHosts() {
	system.WriteFile(
		filepath.Join(o.capture, constant.FixtureNoHosts),
		[]byte{},
		0o644,
	)
}
