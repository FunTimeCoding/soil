package server

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
	"time"
)

func messageEntry(m *message.Message) *server.MessageEntry {
	return &server.MessageEntry{
		Identifier: int(m.Identifier),
		Sender:     m.Sender,
		Recipient:  m.Recipient,
		Body:       m.Body,
		Timestamp:  m.CreateTime.UTC().Format(time.RFC3339),
	}
}
