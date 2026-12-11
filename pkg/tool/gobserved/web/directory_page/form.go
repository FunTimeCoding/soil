package directory_page

import (
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/component/entry"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
)

func (p *Page) Form() gomponents.Node {
	return entry.New(webConstant.RootPath, constant.DirectoryTitle).
		Query().
		Inline().
		Hidden(inventoryConstant.InstanceParameter, p.instance).
		Swap(constant.DirectoryTarget, webConstant.SwapInner).
		Live().
		Search(webConstant.ParameterQuery, constant.FilterLabel, p.query).
		Placeholder(constant.FilterPlaceholder).
		Focus().
		Node()
}
