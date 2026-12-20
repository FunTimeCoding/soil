package store

import "github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"

func (s *Store) CreateCompletion(
	sessionIdentifier string,
	name string,
	kind string,
	topic string,
	summary string,
) error {
	c := completion.New(sessionIdentifier, name, kind, topic, summary)
	c.CompleteTime = s.clock()

	return s.database.Create(c).Error
}
