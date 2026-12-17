package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/refusal"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/go-openapi/strfmt"
	"github.com/prometheus/alertmanager/api/v2/client/alert"
	"github.com/prometheus/alertmanager/api/v2/models"
	"time"
)

func (c *Client) Create(
	x context.Context,
	name string,
	instance string,
	summary string,
	description string,
	generator string,
) error {
	start := time.Now()
	end := start.Add(3 * time.Minute)
	p := alert.NewPostAlertsParamsWithContext(x)
	p.Alerts = append(
		p.Alerts,
		&models.PostableAlert{
			Labels: models.LabelSet{
				constant.AlertnameLabel: name,
				constant.SeverityLabel:  constant.CriticalSeverity,
				constant.InstanceLabel:  instance,
			},
			GeneratorURL: strfmt.URI(generator),
			Annotations: map[string]string{
				constant.SummaryLabel:     summary,
				constant.DescriptionLabel: description,
			},
			StartsAt: strfmt.DateTime(start),
			EndsAt:   strfmt.DateTime(end),
		},
	)
	result, e := c.client.Alert.PostAlerts(p)

	if e != nil {
		return refusal.Classify(e)
	}

	if !result.IsSuccess() {
		return unexpected.Format("unexpected response: %+v", result)
	}

	return nil
}
