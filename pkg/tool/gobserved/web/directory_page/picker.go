package directory_page

import (
	"fmt"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/web/component/chip"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/url"
)

func (p *Page) Picker() gomponents.Node {
	if len(p.instances) < 2 {
		return nil
	}

	var result []gomponents.Node

	for _, name := range p.instances {
		v := url.Values{}
		v.Set(inventoryConstant.InstanceParameter, name)
		c := chip.New(name).Link(
			fmt.Sprintf("%s?%s", webConstant.RootPath, v.Encode()),
		)

		if name == p.instance {
			c.Current()
		}

		result = append(result, c.Node())
	}

	return html.Nav(result...)
}
