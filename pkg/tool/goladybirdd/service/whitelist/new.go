package whitelist

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/store"
)

func New(
	s *store.Store,
	profileDatabase string,
	n face.EventNotifier,
) *Service {
	return &Service{store: s, profileDatabase: profileDatabase, notifier: n}
}
