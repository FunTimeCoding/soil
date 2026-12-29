package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/module_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/rewrite_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/package_scope"
	"testing"
)

func TestPropagateParametersContinuesInReplacingModule(t *testing.T) {
	for _, full := range []bool{false, true} {
		library, o := module_tester.New(t).
			ReplacedLibrary("propagate-parameters-replacer")

		if full {
			o.Workspace.UseFullLoad()
		}

		r, e := o.Symbol.PropagateParameters(
			t.Context(),
			library,
			[]*addition.Parameter{
				module_tester.LibraryParameter("other.test/lib", "Low"),
			},
			nil,
			package_scope.New(),
			false,
		)
		assert.NoError(t, e)
		testutil.AssertBlocked(t, r, 0)
		assert.StringContains(
			t,
			"return Low(x, name)",
			system_tester.New(t).Read(library, "lib.go"),
		)
		assert.StringContains(
			t,
			"func Text(x context.Context) string {",
			system_tester.New(t).Read(library, "private/private.go"),
		)
		user := o.Read("pkg/user/user.go")
		assert.StringContains(
			t,
			"func Text(x context.Context) string {\n\treturn lib.High(x, \"text\")",
			user,
		)
		assert.StringContains(t, `return Text(x) + lib.Low(x, "serve")`, user)
		rewrite_tester.New(t).Compiles(library)
		rewrite_tester.New(t).Compiles(o.Directory)
	}
}

func TestPropagateParametersSkipsFunctionReplacingModuleLacks(t *testing.T) {
	library, o := module_tester.New(t).
		ReplacedLibrary("propagate-parameters-replacer")
	r, e := o.Symbol.PropagateParameters(
		t.Context(),
		library,
		[]*addition.Parameter{
			module_tester.LibraryParameter("other.test/lib", "Low"),
			module_tester.LibraryParameter("other.test/lib/private", "Text"),
		},
		nil,
		package_scope.New(),
		false,
	)
	assert.NoError(t, e)
	testutil.AssertBlocked(t, r, 0)
	rewrite_tester.New(t).Compiles(library)
	rewrite_tester.New(t).Compiles(o.Directory)
}
