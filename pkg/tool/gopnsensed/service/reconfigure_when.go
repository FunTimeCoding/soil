package service

import "context"

func (s *Service) reconfigureWhen(
	x context.Context,
	apply bool,
) error {
	if !apply {
		return nil
	}

	return s.client.ReconfigureDnsmasq(x)
}
