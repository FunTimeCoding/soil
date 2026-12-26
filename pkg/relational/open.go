package relational

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"gorm.io/gorm"
)

func Open(
	l *logger.Logger,
	locator string,
	litePath string,
	options ...connection.Option,
) *gorm.DB {
	if locator != "" {
		return NewMapper(l, locator)
	}

	if litePath != "" {
		return lite.New(l, litePath, options...)
	}

	panic("no database configured")
}
