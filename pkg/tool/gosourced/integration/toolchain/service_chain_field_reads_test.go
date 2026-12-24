package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/field_chain"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"strings"
	"testing"
)

func TestChainFieldReadsChainsEveryRead(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("chain-field-reads/src"),
	)
	r, e := o.Symbol.ChainFieldReads(
		t.Context(),
		o.Directory,
		field_chain.NewRequest(
			"example/pkg/store",
			"Store",
			"database",
			"WithContext",
			[]string{"x"},
			nil,
		),
		false,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	source := o.Read("pkg/store/store.go")
	assert.StringContains(
		t,
		"return s.database.WithContext(x).Find(nil).Count()",
		source,
	)
	assert.StringContains(t, "s.database.WithContext(x),\n", source)
	assert.StringContains(
		t,
		"func count(x context.Context, s *Store) int {\n\treturn s.database.WithContext(x).Count()",
		source,
	)
	assert.StringContains(t, "s.database = d", source)
	assert.StringContains(t, "return &Store{database: d}", source)
	assert.False(t, strings.Contains(source, "WithContext(x).WithContext(x)"))
}

func TestChainFieldReadsTwiceWritesNothingMore(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("chain-field-reads/src"),
	)
	request := field_chain.NewRequest(
		"example/pkg/store",
		"Store",
		"database",
		"WithContext",
		[]string{"x"},
		nil,
	)
	_, e := o.Symbol.ChainFieldReads(t.Context(), o.Directory, request, false)
	assert.NoError(t, e)
	first := o.Read("pkg/store/store.go")
	r, f := o.Symbol.ChainFieldReads(t.Context(), o.Directory, request, false)
	assert.NoError(t, f)
	testutil.AssertBlocked(t, r, 0)
	assert.String(t, first, o.Read("pkg/store/store.go"))
}

func TestChainFieldReadsRefusesReadWithoutArgumentInScope(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("chain-field-reads-refused/src"),
	)
	before := o.Read("pkg/store/store.go")
	r, e := o.Symbol.ChainFieldReads(
		t.Context(),
		o.Directory,
		field_chain.NewRequest(
			"example/pkg/store",
			"Store",
			"database",
			"WithContext",
			[]string{"x"},
			nil,
		),
		false,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 1)
	testutil.AssertBlockedContains(
		t,
		r,
		"Total: argument x does not resolve here",
	)
	assert.String(t, before, o.Read("pkg/store/store.go"))
}

func TestChainFieldReadsRefusesMethodChangingType(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("chain-field-reads/src"),
	)
	before := o.Read("pkg/store/store.go")
	r, e := o.Symbol.ChainFieldReads(
		t.Context(),
		o.Directory,
		field_chain.NewRequest(
			"example/pkg/store",
			"Store",
			"database",
			"Count",
			nil,
			nil,
		),
		false,
	)
	assert.NoError(t, e)
	testutil.AssertBlockedContains(t, r, "a chained read would change its type")
	assert.String(t, before, o.Read("pkg/store/store.go"))
}

func TestChainFieldReadsDryRunWritesNothing(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithFixture("chain-field-reads/src"),
	)
	before := o.Read("pkg/store/store.go")
	r, e := o.Symbol.ChainFieldReads(
		t.Context(),
		o.Directory,
		field_chain.NewRequest(
			"example/pkg/store",
			"Store",
			"database",
			"WithContext",
			[]string{"x"},
			nil,
		),
		true,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	assert.String(t, before, o.Read("pkg/store/store.go"))
}
