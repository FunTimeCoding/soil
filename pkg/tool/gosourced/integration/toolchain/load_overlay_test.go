package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"path/filepath"
	"testing"
)

func TestPackagesLoadsOverlay(t *testing.T) {
	root, e := filepath.EvalSymlinks(t.TempDir())
	assert.NoError(t, e)
	testutil.WriteModFile(t, root, "example")
	system_tester.New(t).Write(
		root,
		"alfa/alfa.go",
		"package alfa\n\nfunc Alfa() {}\n",
	)
	all, _, f := package_loader.Packages(
		root,
		nil,
		map[string][]byte{
			filepath.Join(root, "alfa/alfa.go"): []byte(
				"package alfa\n\nfunc Bravo() {}\n",
			),
		},
		"./alfa",
	)
	assert.NoError(t, f)
	assert.NotNil(t, all[0].Types.Scope().Lookup("Bravo"))
	assert.Nil(t, all[0].Types.Scope().Lookup("Alfa"))
}
