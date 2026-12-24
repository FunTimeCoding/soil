package migrate

import (
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/channel"
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/user"
	"github.com/funtimecoding/soil/pkg/errors"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	errors.Panic(d.AutoMigrate(channel.Stub(), user.Stub()))
}
