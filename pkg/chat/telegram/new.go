package telegram

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/message"
	"github.com/funtimecoding/soil/pkg/chat/telegram/store"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/go-telegram/bot"
	"gorm.io/gorm"
)

func New(
	token string,
	m *gorm.DB,
	receive func(context.Context, *message.Message),
	options ...bot.Option,
) (*Client, error) {
	result := &Client{mapper: m, receive: receive, scope: cancel_scope.New()}

	if m != nil {
		result.store = store.New(m)
	}

	b, e := bot.New(
		token,
		append(
			[]bot.Option{
				bot.WithSkipGetMe(),
				bot.WithDefaultHandler(result.dispatch),
			},
			options...,
		)...,
	)

	if e != nil {
		return nil, e
	}

	result.bot = b

	return result, nil
}
