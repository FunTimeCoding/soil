package manual_transaction

import "gorm.io/gorm"

func (t *Transaction) Database() *gorm.DB {
	return t.database
}
