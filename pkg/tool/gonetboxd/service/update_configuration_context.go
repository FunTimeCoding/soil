package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/context_change"
)

func (s *Service) UpdateConfigurationContext(
	x context.Context,
	name string,
	c *context_change.Change,
) (*configuration_context.Context, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*configuration_context.Context, error) {
			if _, e := s.client.ConfigurationContext(y, name); e != nil {
				return nil, e
			}

			if c.Payload != nil {
				if _, e := s.client.SetConfigurationContextPayload(
					y,
					name,
					c.Payload,
				); e != nil {
					return nil, e
				}
			}

			if c.Weight != nil {
				if _, e := s.client.SetConfigurationContextWeight(
					y,
					name,
					*c.Weight,
				); e != nil {
					return nil, e
				}
			}

			if c.Assignment != nil {
				if _, e := s.client.SetConfigurationContextAssignment(
					y,
					name,
					c.Assignment,
				); e != nil {
					return nil, e
				}
			}

			return s.client.ConfigurationContext(y, name)
		},
	)
}
