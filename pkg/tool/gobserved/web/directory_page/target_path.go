package directory_page

import (
	"fmt"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"net/url"
)

func (p *Page) targetPath(t *target.Target) string {
	v := url.Values{}
	v.Set(inventoryConstant.InstanceParameter, p.instance)
	v.Set(constant.JobParameter, t.Job)
	v.Set(constant.NamespaceParameter, t.Namespace)

	return fmt.Sprintf("%s?%s", constant.TargetPath, v.Encode())
}
