package dashboard

import (
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/grafana/grafana-openapi-client-go/models"
	"time"
)

func FromFull(v *models.DashboardFullWithMeta) *Dashboard {
	model, _ := v.Dashboard.(map[string]any)
	identifier, _ := model[constant.IdentifierKey].(string)
	title, _ := model[constant.TitleKey].(string)
	result := &Dashboard{Identifier: identifier, Title: title, Model: model}

	if v.Meta != nil {
		result.Version = v.Meta.Version
		result.EditedBy = v.Meta.UpdatedBy
		result.EditedAt = time.Time(v.Meta.Updated)
	}

	return result
}
