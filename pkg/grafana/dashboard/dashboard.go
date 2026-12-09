package dashboard

import "github.com/grafana/grafana-openapi-client-go/models"

type Dashboard struct {
	Identifier string
	Title      string
	Raw        *models.Hit
}
