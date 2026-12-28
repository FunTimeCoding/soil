package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/go-openapi/strfmt"
	"github.com/prometheus/alertmanager/api/v2/models"
	"testing"
)

func TestAlertSummaryTakenFromAnnotation(t *testing.T) {
	assert.String(
		t,
		"alfa is down",
		alert.Import(
			&models.GettableAlert{
				Fingerprint: new("a1"),
				Status: &models.AlertStatus{
					State: new(constant.ActiveState),
				},
				StartsAt:    new(strfmt.NewDateTime()),
				Annotations: models.LabelSet{"summary": "alfa is down"},
			},
			locator.New("alert.test"),
		).Summary,
	)
}

func TestAlertSummaryLabelOutranksAnnotation(t *testing.T) {
	assert.String(
		t,
		"from label",
		alert.Import(
			&models.GettableAlert{
				Labels:      models.LabelSet{"summary": "from label"},
				Fingerprint: new("a1"),
				Status: &models.AlertStatus{
					State: new(constant.ActiveState),
				},
				StartsAt:    new(strfmt.NewDateTime()),
				Annotations: models.LabelSet{"summary": "from annotation"},
			},
			locator.New("alert.test"),
		).Summary,
	)
}
