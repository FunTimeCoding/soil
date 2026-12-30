package unreconciled_application

import "time"

type Application struct {
	Identifier uint      `gorm:"primaryKey;autoIncrement;column:identifier"`
	Cluster    string    `gorm:"not null;column:cluster;uniqueIndex:idx_unreconciled_application_cluster_name"`
	Name       string    `gorm:"not null;column:name;uniqueIndex:idx_unreconciled_application_cluster_name"`
	CreateTime time.Time `gorm:"not null;column:create_time"`
}
