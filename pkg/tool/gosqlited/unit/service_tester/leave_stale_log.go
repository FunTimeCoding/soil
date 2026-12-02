package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"os"
)

func (o *Tester) LeaveStaleLog(name string) {
	o.t.Helper()
	path := o.Path(name)
	d := connection.NewForeignChecked(path)
	d.SetMaxOpenConns(1)

	for _, s := range constant.FixtureStaleLog {
		_, e := d.Exec(s)
		assert.FatalOnError(o.t, e)
	}

	saved := map[string][]byte{}

	for _, suffix := range []string{
		constant.WalSuffix,
		constant.SharedMemorySuffix,
	} {
		b, f := os.ReadFile(join.Empty(path, suffix))
		assert.FatalOnError(o.t, f)
		saved[suffix] = b
	}

	assert.FatalOnError(o.t, d.Close())

	for suffix, b := range saved {
		assert.FatalOnError(
			o.t,
			os.WriteFile(join.Empty(path, suffix), b, 0o600),
		)
	}
}
