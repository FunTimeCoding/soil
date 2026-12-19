package attribution

import "time"

type Attribution struct {
	HostKind       string    `gorm:"column:host_kind"`
	HostIdentifier int64     `gorm:"column:host_identifier"`
	HostName       string    `gorm:"column:host_name"`
	SeenAt         time.Time `gorm:"column:seen_at"`
}
