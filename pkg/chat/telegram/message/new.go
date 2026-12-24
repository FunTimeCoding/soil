package message

import (
	"github.com/go-telegram/bot/models"
	"time"
)

func New(m *models.Message) *Message {
	result := &Message{
		Text:   m.Text,
		Create: new(time.Unix(int64(m.Date), 0)),
		Raw:    m,
	}

	if m.From != nil {
		result.Sender = m.From.Username
	}

	return result
}
