package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/rewrite_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"testing"
)

func TestAddParametersSkipsFunctionReplacingModuleLacks(t *testing.T) {
	library, o := module_tester.New(t).
		ReplacedLibrary("add-parameters-replacer-partial")
	r, e := o.Symbol.AddParameters(
		t.Context(),
		library,
		[]*addition.Parameter{
			module_tester.LibraryParameter("other.test/lib", "Log"),
			module_tester.LibraryParameter("other.test/lib/private", "Text"),
		},
		nil,
		false,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	rewrite_tester.New(t).Compiles(library)
	rewrite_tester.New(t).Compiles(o.Directory)
}

func TestAddParametersRejectsPackageListedModuleLacks(t *testing.T) {
	library, o := module_tester.New(t).
		ReplacedLibrary("add-parameters-replacer-partial")
	r, e := o.Symbol.AddParameters(
		t.Context(),
		library,
		[]*addition.Parameter{
			module_tester.LibraryParameter("other.test/lib", "Log"),
			module_tester.LibraryParameter("other.test/lib/missing", "Text"),
		},
		nil,
		true,
	)
	assert.NoError(t, e)
	testutil.AssertBlockedContains(
		t,
		r,
		"package not found: other.test/lib/missing",
	)
}
