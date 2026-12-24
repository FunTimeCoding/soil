package telegram

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/telegram/message"
	"github.com/funtimecoding/soil/pkg/chat/telegram/migrate"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"gorm.io/gorm"
)

func NewEnvironment(
	x context.Context,
	receive func(context.Context, *message.Message),
) *Client {
	var m *gorm.DB

	if path := environment.Optional(constant.TelegramDatabaseEnvironment); path != "" {
		m = lite.New(logger.New(x), path)
		migrate.AutoMigrate(m.WithContext(x))
	}

	result, e := New(
		environment.Required(constant.TelegramTokenEnvironment),
		m,
		receive,
	)
	errors.Panic(e)

	return result
}
