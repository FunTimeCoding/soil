package manual_transaction

import "gorm.io/gorm"

type Transaction struct {
	database *gorm.DB
}
