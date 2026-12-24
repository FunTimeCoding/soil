package seed_store_tester

import "gorm.io/gorm"

func (o *Tester) Mapper() *gorm.DB {
	return o.mapper
}
