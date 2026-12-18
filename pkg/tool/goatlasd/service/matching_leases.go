package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"

func (s *Service) MatchingLeases(
	place string,
	unclaimed bool,
) ([]*lease.Lease, error) {
	return s.store.MatchingLeases(place, unclaimed)
}
