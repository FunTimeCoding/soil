package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/address_change"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) UpdateAddress(
	x context.Context,
	identifier int64,
	d *address_change.Change,
) (*internet_address.Address, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*internet_address.Address, error) {
			return s.client.UpdateAddress(y, identifier, d)
		},
	)
}
