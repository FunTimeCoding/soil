package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/refusal"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	"github.com/prometheus/alertmanager/api/v2/client/silence"
	"github.com/prometheus/alertmanager/api/v2/models"
	"time"
)

func (c *Client) postMatchers(
	x context.Context,
	identifier string,
	matchers models.Matchers,
	author string,
	comment string,
	start time.Time,
	end time.Time,
) (string, error) {
	if author == "" {
		return "", validation.New("silence author is required")
	}

	if comment == "" {
		comment = constant.NoComment
	}

	p := silence.NewPostSilencesParamsWithContext(x)
	p.Silence = &models.PostableSilence{
		ID:        identifier,
		Comment:   &comment,
		CreatedBy: &author,
		Matchers:  matchers,
		StartsAt:  new(soilTime.Scan(start)),
		EndsAt:    new(soilTime.Scan(end)),
	}
	r, e := c.client.Silence.PostSilences(p)

	if e != nil {
		return "", refusal.Classify(e)
	}

	return r.Payload.SilenceID, nil
}
