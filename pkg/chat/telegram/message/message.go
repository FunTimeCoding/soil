package message

import (
	"github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"time"
)

type Message struct {
	Sender string
	Text   string
	Create *time.Time
	Update *tgbotapi.Update
	Raw    *tgbotapi.Message
}
