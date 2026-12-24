package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
)

func (s *Store) CreateCompletion(
	x context.Context,
	sessionIdentifier string,
	name string,
	kind string,
	topic string,
	summary string,
) error {
	c := completion.New(sessionIdentifier, name, kind, topic, summary)
	c.CompleteTime = s.clock()

	return s.database.WithContext(x).Create(c).Error
}
