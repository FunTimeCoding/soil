package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/rewrite_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"testing"
)

func TestAddParametersLetsForeignMemberLeaveFamily(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("add-parameters-family-foreign/src"),
	)
	server := o.Read("pkg/server/server.go")
	r, e := o.Symbol.AddParameters(
		t.Context(),
		o.Directory,
		[]*addition.Parameter{module_tester.StartContext()},
		nil,
		false,
	)
	assert.FatalOnError(t, e)
	testutil.AssertBlocked(t, r, 0)
	assert.StringContains(
		t,
		"example/pkg/server.Server leaves the family: its Start is declared in net/http/httptest",
		rewrite_tester.JoinedConcerns(r),
	)
	assert.StringContains(
		t,
		"func (c *Clock) Start(x context.Context) {}",
		o.Read("pkg/clock/clock.go"),
	)
	assert.String(t, server, o.Read("pkg/server/server.go"))
	rewrite_tester.New(t).Compiles(o.Directory)
}

func TestAddParametersRefusesRewriteThatWouldNotCompile(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("add-parameters-family-foreign-used/src"),
	)
	before := rewrite_tester.New(t).DirectoryTree(o.Directory)
	r, e := o.Symbol.AddParameters(
		t.Context(),
		o.Directory,
		[]*addition.Parameter{module_tester.StartContext()},
		nil,
		false,
	)
	assert.FatalOnError(t, e)
	testutil.AssertBlockedContains(t, r, "the rewrite would not compile")
	assert.StringContains(
		t,
		"pkg/use/serve.go",
		rewrite_tester.JoinedConcerns(r),
	)
	assert.String(t, before, rewrite_tester.New(t).DirectoryTree(o.Directory))
}
