package refusal

import "github.com/grafana/grafana-openapi-client-go/models"

type carrying interface {
	error
	GetPayload() *models.ErrorResponseBody
}
