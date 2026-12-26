package timeline_entry

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
	"time"
)

func New(e *event.Event) *Entry {
	return &Entry{
		Identifier:        e.Identifier,
		SessionIdentifier: e.SessionIdentifier,
		Timestamp:         e.CreateTime.UTC().Format(time.RFC3339),
		Kind:              e.Kind,
		Actor:             e.Actor,
		Metadata:          e.Metadata,
	}
}
