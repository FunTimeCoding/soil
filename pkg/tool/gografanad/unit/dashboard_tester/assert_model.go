package dashboard_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/strings/join"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
)

func (o *Tester) AssertModel(identifier string) {
	o.t.Helper()
	expected := fixture.Read(
		systemConstant.GrafanaPath,
		join.Empty(identifier, constant.FixtureModelExtension),
	)
	assert.String(
		o.t,
		o.canonical([]byte(expected)),
		o.canonical(notation.Marshal(o.Model(identifier))),
	)
}
