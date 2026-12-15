package service

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"

func (s *Service) AlertsByIdentifier(
	identifiers []uint,
) ([]record.Record, error) {
	return s.reader.ByIdentifiers(identifiers)
}
