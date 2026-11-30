package goreach

import (
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/source/warm_forest"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"os"
	"slices"
)

func Run(
	i *inventory.Inventory,
	root string,
	transcript string,
	documents bool,
) error {
	r, edits, files, e := Reach(warm_forest.New(), i, root, transcript)

	if e != nil {
		return e
	}

	writer.Print(os.Stderr, "%s\n", Announcement(r, edits, files))
	result := r.Packages

	if documents {
		result = slices.Concat(result, r.Documents)
	}

	for _, d := range result {
		writer.Print(os.Stdout, "%s\n", d)
	}

	return nil
}
