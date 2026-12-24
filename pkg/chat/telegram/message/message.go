package message

import (
	"github.com/go-telegram/bot/models"
	"time"
)

type Message struct {
	Sender string
	Text   string
	Create *time.Time
	Raw    *models.Message
}
