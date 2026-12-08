package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/source/unit/module_graph_tester"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestUpdateFollowsBodyEdit(t *testing.T) {
	_, user := module_graph_tester.New(t).Replaced()
	module_graph_tester.New(t).Updated(
		user,
		func() {
			system_tester.New(t).Write(
				user,
				"user/user.go",
				"package user\n\nimport \"other.test/lib\"\n\nfunc Use() string {\n\treturn lib.Name() + \"!\"\n}\n",
			)
		},
	)
}

func TestUpdateFollowsNewPackageAndImport(t *testing.T) {
	_, user := module_graph_tester.New(t).Replaced()
	g := module_graph_tester.New(t).Updated(
		user,
		func() {
			system_tester.New(t).Write(
				user,
				"extra/extra.go",
				"package extra\n\nfunc Extra() string {\n\treturn \"extra\"\n}\n",
			)
			system_tester.New(t).Write(
				user,
				"user/user.go",
				"package user\n\nimport (\n\t\"example/extra\"\n\t\"other.test/lib\"\n)\n\nfunc Use() string {\n\treturn lib.Name() + extra.Extra()\n}\n",
			)
		},
	)
	assert.NotNil(t, g.Nodes["example/extra"])
}

func TestUpdateFollowsDeletedPackage(t *testing.T) {
	_, user := module_graph_tester.New(t).Replaced()
	g := module_graph_tester.New(t).Updated(
		user,
		func() {
			assert.FatalOnError(t, os.RemoveAll(filepath.Join(user, "user")))
		},
	)
	assert.Nil(t, g.Nodes["example/user"])
	assert.Nil(t, g.Nodes["other.test/lib"])
}

func TestUpdateFollowsTestOnlyDirectory(t *testing.T) {
	_, user := module_graph_tester.New(t).Replaced()
	module_graph_tester.New(t).Updated(
		user,
		func() {
			system_tester.New(t).Write(
				user,
				"charlie/unit/only_test.go",
				"package unit\n\nimport (\n\t\"example/user\"\n\t\"testing\"\n)\n\nfunc TestOnly(t *testing.T) {\n\t_ = user.Use()\n}\n",
			)
		},
	)
}

func TestUpdateRebuildsWhenTagsChange(t *testing.T) {
	_, user := module_graph_tester.New(t).Replaced()
	tagged := "//go:build custom\n\npackage user\n\nfunc Tagged() string {\n\treturn \"tagged\"\n}\n"
	g := module_graph_tester.New(t).Updated(
		user,
		func() {
			system_tester.New(t).Write(user, "user/tagged.go", tagged)
		},
	)
	assert.Strings(t, []string{"custom"}, g.Tags)
	module_graph_tester.New(t).Updated(
		user,
		func() {
			assert.FatalOnError(
				t,
				os.Remove(filepath.Join(user, "user/tagged.go")),
			)
		},
	)
}

func TestUpdateFollowsReplacedModule(t *testing.T) {
	library, user := module_graph_tester.New(t).Replaced()
	system_tester.New(t).Write(
		library,
		"q/q.go",
		"package q\n\nfunc Q() string {\n\treturn \"q\"\n}\n",
	)
	g := module_graph_tester.New(t).Updated(
		user,
		func() {
			system_tester.New(t).Write(
				library,
				"lib.go",
				"package lib\n\nimport \"other.test/lib/q\"\n\nfunc Name() string {\n\treturn q.Q()\n}\n",
			)
		},
	)
	assert.NotNil(t, g.Nodes["other.test/lib/q"])
	g = module_graph_tester.New(t).Updated(
		user,
		func() {
			system_tester.New(t).Write(
				library,
				"lib.go",
				"package lib\n\nfunc Name() string {\n\treturn \"lib\"\n}\n",
			)
		},
	)
	assert.Nil(t, g.Nodes["other.test/lib/q"])
}

func TestUpdateKeepsWhatUnchangedReplacedPackageReaches(t *testing.T) {
	library, user := module_graph_tester.New(t).Replaced()
	system_tester.New(t).Write(
		library,
		"q/q.go",
		"package q\n\nfunc Q() string {\n\treturn \"q\"\n}\n",
	)
	system_tester.New(t).Write(
		library,
		"lib.go",
		"package lib\n\nimport \"other.test/lib/q\"\n\nfunc Name() string {\n\treturn q.Q()\n}\n",
	)
	g := module_graph_tester.New(t).Updated(
		user,
		func() {
			system_tester.New(t).Write(
				user,
				"user/more.go",
				"package user\n\nfunc More() string {\n\treturn \"more\"\n}\n",
			)
		},
	)
	assert.NotNil(t, g.Nodes["other.test/lib/q"])
}

func TestUpdateRebuildsWhenGoModChanges(t *testing.T) {
	library, user := module_graph_tester.New(t).Replaced()
	module_graph_tester.New(t).Updated(
		user,
		func() {
			system_tester.New(t).Write(
				user,
				"go.mod",
				fmt.Sprintf(
					"module example\n\ngo 1.22\n\nrequire other.test/lib v0.0.0\n\nreplace other.test/lib => %s\n\n// edited\n",
					library,
				),
			)
		},
	)
}

func TestUpdateIgnoresWhatModuleDoesNotBuild(t *testing.T) {
	_, user := module_graph_tester.New(t).Replaced()
	module_graph_tester.New(t).Updated(
		user,
		func() {
			system_tester.New(t).Write(
				user,
				"user/testdata/fixture.go",
				"package fixture\n",
			)
		},
	)
}

func TestUpdateReadsThroughForest(t *testing.T) {
	_, user := module_graph_tester.New(t).Replaced()
	f := warm_forest.New()
	previous := module_graph.Build(f, user)
	system_tester.New(t).Write(
		user,
		"extra/extra.go",
		"package extra\n\nfunc Extra() string {\n\treturn \"extra\"\n}\n",
	)
	system_tester.New(t).Write(
		user,
		"user/user.go",
		"package user\n\nimport (\n\t\"example/extra\"\n\t\"other.test/lib\"\n)\n\nfunc Use() string {\n\treturn lib.Name() + extra.Extra()\n}\n",
	)
	f.Refresh()
	_, e := f.Tree(user).ReadFile("user/user.go")
	assert.FatalOnError(t, e)
	system_tester.New(t).Write(
		user,
		"user/user.go",
		"package user\n\nimport \"other.test/lib\"\n\nfunc Use() string {\n\treturn lib.Name()\n}\n",
	)
	updated := module_graph.Update(
		f,
		previous,
		user,
		[]string{
			filepath.Join(user, "extra", "extra.go"),
			filepath.Join(user, "user", "user.go"),
		},
	)
	assert.True(
		t,
		slices.Contains(updated.Nodes["example/user"].Imports, "example/extra"),
	)
}
