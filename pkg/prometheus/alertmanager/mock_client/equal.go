package mock_client

import "github.com/prometheus/alertmanager/api/v2/models"

func equal(
	name string,
	value string,
) *models.Matcher {
	return &models.Matcher{
		Name:    &name,
		Value:   &value,
		IsEqual: new(true),
		IsRegex: new(false),
	}
}
