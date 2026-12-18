package pause_store

import "gorm.io/gorm"

type Store struct {
	mapper    *gorm.DB
	tableName string
}
