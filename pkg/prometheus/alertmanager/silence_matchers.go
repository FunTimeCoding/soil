package alertmanager

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/prometheus/alertmanager/api/v2/models"
	"github.com/prometheus/alertmanager/pkg/labels"
)

func silenceMatchers(
	alert string,
	narrow labels.Matchers,
) models.Matchers {
	result := models.Matchers{
		{
			Name:    new(constant.AlertnameLabel),
			Value:   &alert,
			IsRegex: new(false),
			IsEqual: new(true),
		},
	}

	for _, m := range narrow {
		result = append(
			result,
			&models.Matcher{
				Name:  new(m.Name),
				Value: new(m.Value),
				IsRegex: new(
					m.Type == labels.MatchRegexp || m.Type == labels.MatchNotRegexp,
				),
				IsEqual: new(
					m.Type == labels.MatchEqual || m.Type == labels.MatchRegexp,
				),
			},
		)
	}

	return result
}
