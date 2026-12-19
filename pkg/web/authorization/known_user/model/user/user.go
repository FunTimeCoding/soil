package user

import "time"

type User struct {
	Subject       string    `gorm:"primaryKey;column:subject"`
	Name          string    `gorm:"column:name"`
	LastVisitTime time.Time `gorm:"column:last_visit_time"`
}
