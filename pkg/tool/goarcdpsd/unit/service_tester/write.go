package service_tester

import (
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func (o *Tester) Write(
	name string,
	content string,
) {
	o.t.Helper()
	system.WriteFile(filepath.Join(o.Logs, name), []byte(content), 0o600)
}
