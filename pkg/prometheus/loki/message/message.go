package message

import "time"

type Message struct {
	Time   time.Time
	Stream string
	Type   string
	Text   string
	Values map[string]any
	Labels map[string]string
}
