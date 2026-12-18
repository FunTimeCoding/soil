package attribution

import "time"

type Attribution struct {
	HostKind       string    `gorm:"column:place_kind"`
	HostIdentifier int64     `gorm:"column:place_identifier"`
	HostName       string    `gorm:"column:place_name"`
	SeenAt         time.Time `gorm:"column:seen_at"`
}
