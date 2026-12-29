package parameter_propagation

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"

func (p *Propagation) Drain() []*addition.Parameter {
	result := p.pending
	p.pending = nil

	return result
}
