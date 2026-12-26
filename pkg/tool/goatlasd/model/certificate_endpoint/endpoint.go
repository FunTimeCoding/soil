package certificate_endpoint

import "time"

type Endpoint struct {
	Identifier           uint      `gorm:"primaryKey;column:identifier"`
	Source               string    `gorm:"column:source"`
	Target               string    `gorm:"column:target"`
	Port                 int       `gorm:"column:port"`
	Certificate          string    `gorm:"column:certificate"`
	CertificateNamespace string    `gorm:"column:certificate_namespace"`
	ObserveTime          time.Time `gorm:"column:observe_time"`
}
