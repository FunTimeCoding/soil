package alertmanager

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/refusal"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	"github.com/prometheus/alertmanager/api/v2/client/silence"
	"github.com/prometheus/alertmanager/api/v2/models"
	"time"
)

func (c *Client) PostSilence(
	identifier string,
	alert string,
	comment string,
	start time.Time,
	end time.Time,
) (string, error) {
	if c.author == "" {
		return "", validation.New("silence author is required")
	}

	if comment == "" {
		comment = constant.NoComment
	}

	p := silence.NewPostSilencesParams()
	p.Silence = &models.PostableSilence{
		ID: identifier,
		Silence: models.Silence{
			Comment:   &comment,
			CreatedBy: &c.author,
			Matchers: []*models.Matcher{
				{
					Name:    new(constant.AlertnameLabel),
					Value:   &alert,
					IsRegex: new(false),
				},
			},
			StartsAt: new(soilTime.Scan(start)),
			EndsAt:   new(soilTime.Scan(end)),
		},
	}
	r, e := c.client.Silence.PostSilences(p)

	if e != nil {
		return "", refusal.Classify(e)
	}

	return r.Payload.SilenceID, nil
}
