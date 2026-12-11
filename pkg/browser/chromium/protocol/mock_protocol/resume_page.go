package mock_protocol

import "context"

func (p *Protocol) ResumePage(x context.Context) error {
	if p.behaviour != nil {
		return p.behaviour.ResumePage(x)
	}

	return nil
}
