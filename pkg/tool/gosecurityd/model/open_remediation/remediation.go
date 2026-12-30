package open_remediation

import "time"

type Remediation struct {
	Identifier uint      `gorm:"primarykey;column:id"`
	Subject    string    `gorm:"not null;uniqueIndex"`
	CreateTime time.Time `gorm:"not null;autoCreateTime"`
}
