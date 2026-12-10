package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_range"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) InternetAddressRanges(x context.Context) ([]*internet_address_range.Range, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*internet_address_range.Range, error) {
			return s.client.InternetAddressRanges(y)
		},
	)
}
