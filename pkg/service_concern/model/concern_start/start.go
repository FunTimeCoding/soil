package concern_start

import "time"

type Start struct {
	Identifier uint      `gorm:"primaryKey;autoIncrement;column:identifier"`
	Kind       string    `gorm:"not null;column:kind;uniqueIndex:idx_concern_start_kind_source_subject"`
	Source     string    `gorm:"not null;column:source;uniqueIndex:idx_concern_start_kind_source_subject"`
	Subject    string    `gorm:"not null;column:subject;uniqueIndex:idx_concern_start_kind_source_subject"`
	StartTime  time.Time `gorm:"not null;column:start_time"`
}
