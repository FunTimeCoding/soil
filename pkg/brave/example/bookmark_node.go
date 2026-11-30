package example

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/brave"
	"github.com/funtimecoding/soil/pkg/brave/bookmark/node"
	"github.com/funtimecoding/soil/pkg/brave/constant"
	"github.com/funtimecoding/soil/pkg/brave/types/directory_group"
	"github.com/funtimecoding/soil/pkg/console"
)

func BookmarkNode() {
	a := argument.NewSimple("bookmark-node")
	a.Integer(argumentConstant.Depth, 0, "")
	a.ParseSimple()
	depth := a.GetInteger(argumentConstant.Depth)
	directory := a.RequiredPositional(0, "DIRECTORY")
	b := brave.MustBookmark(settings(), constant.DefaultProfile)
	f := constant.Format
	d := node.MustDirectory(node.New(b.Root.Bar), directory)
	console.Format("Root: %s\n", d.Format(f))

	if depth > 0 {
		node.WalkLevels(
			d,
			depth,
			func(o *node.Node) {
				console.Line(o.Format(f))
			},
		)
	} else {
		for _, l := range node.Collect(d) {
			console.Line(l.Format(f))
		}
	}

	for _, g := range directory_group.GroupByDirectory(d) {
		console.Format("Group %s (%d)\n", g.Directory.Name, len(g.Links))
	}
}
