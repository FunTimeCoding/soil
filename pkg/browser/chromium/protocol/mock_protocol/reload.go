package mock_protocol

import "context"

func (p *Protocol) Reload(x context.Context) error {
	if p.behaviour != nil {
		return p.behaviour.Reload(x)
	}

	return nil
}
