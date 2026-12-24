package attribution

import "time"

type Attribution struct {
	HostKind       string    `gorm:"column:host_kind"`
	HostIdentifier int64     `gorm:"column:host_identifier"`
	HostName       string    `gorm:"column:host_name"`
	ObserveTime    time.Time `gorm:"column:observe_time"`
}
