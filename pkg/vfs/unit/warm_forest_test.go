package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestWarmForestAnswersEachCallerSinceItsOwnGeneration(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.go", "package alfa\n")
	system_tester.New(t).Write(root, "bravo.go", "package alfa\n")
	f := warm_forest.New()
	first := f.Generation(root)
	system_tester.New(t).Write(root, "alfa.go", "package alfa\n\nvar A = 1\n")
	f.Refresh()
	changes, second := f.Changed(first)
	assert.Strings(t, []string{"alfa.go"}, changes[root])
	changes, _ = f.Changed(second)
	assert.Count(t, 0, changes[root])
	assert.FatalOnError(t, os.Remove(filepath.Join(root, "bravo.go")))
	system_tester.New(t).Write(root, "charlie/delta.go", "package charlie\n")
	f.Refresh()
	changes, _ = f.Changed(first)
	assert.Strings(
		t,
		[]string{".", "alfa.go", "bravo.go", "charlie", "charlie/delta.go"},
		changes[root],
	)
	changes, third := f.Changed(second)
	assert.Strings(
		t,
		[]string{".", "bravo.go", "charlie", "charlie/delta.go"},
		changes[root],
	)
	f.Refresh()
	assert.Integer(t, third, f.Generation(root))
}

func TestWarmForestNumbersDriftSeenOnRead(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.go", "package alfa\n")
	f := warm_forest.New()
	first := f.Generation(root)
	system_tester.New(t).Write(root, "alfa.go", "package alfa\n\nvar A = 1\n")
	b, e := f.Tree(root).ReadFile("alfa.go")
	assert.FatalOnError(t, e)
	assert.String(t, "package alfa\n\nvar A = 1\n", string(b))
	changes, second := f.Changed(first)
	assert.Strings(t, []string{"alfa.go"}, changes[root])
	f.Refresh()
	changes, _ = f.Changed(second)
	assert.Count(t, 0, changes[root])
}

func TestWarmForestReadsWhileRefreshing(t *testing.T) {
	root := t.TempDir()

	for i := range 20 {
		system_tester.New(t).Write(
			root,
			fmt.Sprintf("alfa/%d.go", i),
			"package alfa\n",
		)
	}

	f := warm_forest.New()
	f.Tree(root)
	var group sync.WaitGroup

	for i := range 4 {
		group.Go(
			func() {
				for range 50 {
					if i == 0 {
						system_tester.New(t).Write(
							root,
							"alfa/0.go",
							"package alfa\n\nvar Bravo = 1\n",
						)
						f.Refresh()

						continue
					}

					tree, _, _ := f.FindTree(root)
					tree.Visit(
						func(string, *tree_entry.Entry) bool {
							return true
						},
						func(
							p string,
							_ *tree_entry.Entry,
						) {
							tree.Content(p)
						},
					)
				}
			},
		)
	}

	group.Wait()
}

func TestWarmForestListsWhileReadsDrop(t *testing.T) {
	root := t.TempDir()

	for i := range 20 {
		system_tester.New(t).Write(
			root,
			fmt.Sprintf("alfa/%d.go", i),
			"package alfa\n",
		)
	}

	f := warm_forest.New()
	tree := f.Tree(root)

	for i := range 20 {
		assert.FatalOnError(
			t,
			os.Remove(filepath.Join(root, "alfa", fmt.Sprintf("%d.go", i))),
		)
	}

	var group sync.WaitGroup

	for i := range 20 {
		group.Go(
			func() {
				tree.Content(fmt.Sprintf("alfa/%d.go", i))
				tree.Visit(
					func(string, *tree_entry.Entry) bool {
						return true
					},
					func(string, *tree_entry.Entry) {},
				)
				tree.Entry(fmt.Sprintf("alfa/%d.go", (i+1)%20))
			},
		)
	}

	group.Wait()
	assert.Count(t, 0, tree.Children("alfa"))
}
