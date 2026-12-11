package directory_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) target(t *target.Target) gomponents.Node {
	filtered := p.query != ""

	return html.Details(
		html.Class(constant.DirectoryTargetClass),
		gomponents.If(filtered, html.Open()),
		gomponents.If(!filtered, extended.Get(p.targetPath(t))),
		gomponents.If(!filtered, extended.Trigger(webConstant.TriggerOpened)),
		gomponents.If(!filtered, extended.Target(constant.DirectoryBodyTarget)),
		gomponents.If(!filtered, extended.Swap(webConstant.SwapInner)),
		p.summary(t),
		html.Div(html.Class(constant.DirectoryBodyClass), p.body(t)),
	)
}
