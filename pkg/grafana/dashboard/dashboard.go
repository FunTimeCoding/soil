package dashboard

import (
	"github.com/grafana/grafana-openapi-client-go/models"
	"time"
)

type Dashboard struct {
	Identifier string
	Title      string
	Tags       []string
	Version    int64
	EditedBy   string
	EditedAt   time.Time
	Model      map[string]any
	Raw        *models.Hit
}
