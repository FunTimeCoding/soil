package relational

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"gorm.io/gorm"
)

func CloseMapper(m *gorm.DB) {
	d, e := m.DB()
	errors.Panic(e)
	errors.Panic(d.Close())
}
