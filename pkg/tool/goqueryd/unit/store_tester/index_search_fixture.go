package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
)

func (o *Tester) indexSearchFixture() {
	o.t.Helper()
	o.AddCollection(
		"test",
		fixture.Path(systemConstant.SearchPath),
		constant.DefaultGlob,
	)
	o.Index("test")
}
