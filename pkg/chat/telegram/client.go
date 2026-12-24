package telegram

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/message"
	"github.com/funtimecoding/soil/pkg/chat/telegram/store"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/go-telegram/bot"
	"gorm.io/gorm"
	"sync"
)

type Client struct {
	bot     *bot.Bot
	mapper  *gorm.DB
	store   *store.Store
	receive func(context.Context, *message.Message)
	scope   *cancel_scope.Scope
	running sync.WaitGroup
}
