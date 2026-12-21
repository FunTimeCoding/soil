package schema

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"gorm.io/gorm"
)

func DropTable(
	d *gorm.DB,
	name string,
) {
	errors.Panic(d.Migrator().DropTable(name))
}
