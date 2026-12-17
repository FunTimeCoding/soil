package main

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/keepass"
	keepassConstant "github.com/funtimecoding/soil/pkg/keepass/constant"
	"github.com/funtimecoding/soil/pkg/keepass/types/entry_query"
)

func main() {
	c := keepass.NewEnvironment()
	entry := c.Root().Groups[0].Groups[0].Entries[0]
	console.Line(entry.GetTitle())

	if false {
		console.Line(entry.GetPassword())
	}

	directory, _, e := c.Entry(
		entry_query.New().Title(keepassConstant.DirectoryTitle),
	)
	errors.PanicOnError(e)
	console.Format("Entry: %+v\n", directory)
}
