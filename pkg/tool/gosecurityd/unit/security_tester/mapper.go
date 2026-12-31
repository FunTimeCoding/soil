package security_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/migrate"
	"gorm.io/gorm"
	"path/filepath"
)

func (o *Tester) mapper() *gorm.DB {
	o.t.Helper()

	if o.database != nil {
		return o.database
	}

	o.database = lite.New(
		logger.New(o.t.Context()),
		filepath.Join(o.t.TempDir(), "security.sqlite"),
	)
	o.t.Cleanup(func() { relational.CloseMapper(o.database) })
	migrate.AutoMigrate(o.database.WithContext(o.t.Context()))

	return o.database
}
