package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/rewrite_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"testing"
)

func TestAddParametersTakesTypeFromPartlyLoadedPackage(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("add-parameters-partial/src"),
	)
	r, e := o.Symbol.AddParameters(
		t.Context(),
		o.Directory,
		[]*addition.Parameter{
			addition.NewParameter(
				"example/pkg/meter",
				"Poll",
				"Meter",
				"x",
				"context.Context",
				0,
				"t.Context()",
			),
		},
		nil,
		false,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	assert.StringContains(
		t,
		"func (m *Meter) Poll(x context.Context) {",
		o.Read("pkg/meter/meter.go"),
	)
	assert.StringContains(
		t,
		"(&meter.Meter{}).Poll(t.Context())",
		o.Read("pkg/meter/meter_test.go"),
	)
	rewrite_tester.New(t).Compiles(o.Directory)
}

func TestAddParametersKeepsGraphPackageOverSeparateLoad(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("add-parameters-partial/src"),
	)
	r, e := o.Symbol.AddParameters(
		t.Context(),
		o.Directory,
		[]*addition.Parameter{
			addition.NewParameter(
				"example/pkg/meter",
				"Poll",
				"Meter",
				"x",
				"context.Context",
				0,
				"t.Context()",
			),
			addition.NewParameter(
				"example/pkg/meter",
				"Label",
				"",
				"h",
				"http.Header",
				0,
				"nil",
			),
		},
		[]string{"net/http"},
		false,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	assert.StringContains(
		t,
		"(&meter.Meter{}).Poll(t.Context())",
		o.Read("pkg/meter/meter_test.go"),
	)
	rewrite_tester.New(t).Compiles(o.Directory)
}
