package mock_protocol

import "github.com/funtimecoding/soil/pkg/browser/face"

func (p *Protocol) SetBehaviour(h face.ChromiumPageBehaviour) {
	p.behaviour = h
}
