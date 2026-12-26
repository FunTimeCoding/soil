package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/call_replacement"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"strings"
	"testing"
)

func TestReplaceCallsTakesFirstAlternativeInScope(t *testing.T) {
	o := service_tester.New(t, service_tester.WithFixture("replace-calls/src"))
	r, e := o.Symbol.ReplaceCalls(
		t.Context(),
		o.Directory,
		call_replacement.NewRequest(
			"context",
			"Background",
			[]string{"t", "t.Context()", "o.t.Context()"},
			nil,
			nil,
			false,
		),
		false,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	source := o.Read("pkg/probe/probe_test.go")
	assert.Integer(t, 2, strings.Count(source, "Ask(t.Context())"))
	assert.StringContains(t, "return Ask(o.t.Context())", source)
	assert.False(t, strings.Contains(source, "Background"))
	assert.False(t, strings.Contains(source, "\"context\""))
}

func TestReplaceCallsRefusesCallWithoutAlternativeInScope(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("replace-calls-refused/src"),
	)
	production := o.Read("pkg/probe/probe.go")
	test := o.Read("pkg/probe/probe_test.go")
	r, e := o.Symbol.ReplaceCalls(
		t.Context(),
		o.Directory,
		call_replacement.NewRequest(
			"context",
			"Background",
			[]string{"t.Context()"},
			nil,
			nil,
			false,
		),
		false,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 1)
	testutil.AssertBlockedContains(t, r, "Root: no alternative resolves here")
	assert.String(t, production, o.Read("pkg/probe/probe.go"))
	assert.String(t, test, o.Read("pkg/probe/probe_test.go"))
}

func TestReplaceCallsPartialLeavesUnresolvedCallForHand(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("replace-calls-refused/src"),
	)
	production := o.Read("pkg/probe/probe.go")
	r, e := o.Symbol.ReplaceCalls(
		t.Context(),
		o.Directory,
		call_replacement.NewRequest(
			"context",
			"Background",
			[]string{"t.Context()"},
			nil,
			nil,
			true,
		),
		false,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	assert.String(t, production, o.Read("pkg/probe/probe.go"))
	assert.StringContains(
		t,
		"if Ask(t.Context()) != nil {",
		o.Read("pkg/probe/probe_test.go"),
	)
}

func TestReplaceCallsDryRunWritesNothing(t *testing.T) {
	o := service_tester.New(t, service_tester.WithFixture("replace-calls/src"))
	before := o.Read("pkg/probe/probe_test.go")
	r, e := o.Symbol.ReplaceCalls(
		t.Context(),
		o.Directory,
		call_replacement.NewRequest(
			"context",
			"Background",
			[]string{"t.Context()", "o.t.Context()"},
			nil,
			nil,
			false,
		),
		true,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	assert.String(t, before, o.Read("pkg/probe/probe_test.go"))
}
