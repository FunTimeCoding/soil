package directory_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"github.com/funtimecoding/soil/pkg/web/component/chip"
	"github.com/funtimecoding/soil/pkg/web/component/highlight"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) summary(t *target.Target) gomponents.Node {
	var namespace gomponents.Node

	if t.Namespace != "" {
		namespace = gomponents.Group{
			gomponents.Text(" "),
			html.Small(highlight.New(t.Namespace, p.terms...).Node()),
		}
	}

	return html.Summary(
		html.Strong(highlight.New(t.Job, p.terms...).Node()),
		namespace,
		html.Span(
			html.Class(constant.DirectoryCountClass),
			gomponents.Text(
				fmt.Sprintf(" %d metrics · %d used", len(t.Metrics), t.Used()),
			),
		),
		gomponents.If(t.Own, chip.New(constant.OwnChip).Node()),
		gomponents.If(t.Favourite, chip.New(constant.FavouriteChip).Node()),
	)
}
