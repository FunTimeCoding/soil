package start_time_store

import "gorm.io/gorm"

type Store struct {
	mapper *gorm.DB
}
