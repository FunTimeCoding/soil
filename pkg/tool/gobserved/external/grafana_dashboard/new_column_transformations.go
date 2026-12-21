package grafana_dashboard

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/panel"
)

func newColumnTransformations(p *panel.Panel) []*request.Transformation {
	if len(p.Columns) == 0 {
		return nil
	}

	include := request.NewFieldNames()
	organize := request.NewOrganizeOptions()

	for i, c := range p.Columns {
		include.Names = append(include.Names, c.Key)
		organize.Index[c.Key] = i
		organize.Rename[c.Key] = c.Value
	}

	return []*request.Transformation{
		request.NewTransformation(
			grafanaConstant.FilterTransformation,
			request.NewFilterOptions(include),
		),
		request.NewTransformation(
			grafanaConstant.OrganizeTransformation,
			organize,
		),
	}
}
