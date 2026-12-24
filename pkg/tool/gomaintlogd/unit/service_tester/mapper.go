package service_tester

import "gorm.io/gorm"

func (o *Tester) Mapper() *gorm.DB {
	return o.database
}
