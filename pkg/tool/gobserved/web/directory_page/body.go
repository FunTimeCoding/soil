package directory_page

import (
	"fmt"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"github.com/funtimecoding/soil/pkg/web/component/load"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"net/url"
)

func (p *Page) body(t *target.Target) gomponents.Node {
	if p.query != "" {
		return p.Table(t)
	}

	v := url.Values{}
	v.Set(inventoryConstant.InstanceParameter, p.instance)
	v.Set(webConstant.ParameterQuery, t.Job)

	return load.New(
		fmt.Sprintf("%s?%s", webConstant.RootPath, v.Encode()),
		constant.LoadMetrics,
	).Node()
}
