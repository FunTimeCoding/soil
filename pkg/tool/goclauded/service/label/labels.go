package label

import "github.com/funtimecoding/soil/pkg/tool/goclauded/store/label"

func (s *Service) Labels(sessionIdentifier string) ([]label.Label, error) {
	rows, e := s.store.Labels(sessionIdentifier)

	return group(rows), e
}
