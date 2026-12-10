package protocol

import "context"

func (p *Protocol) FillNode(
	x context.Context,
	backendNodeIdentifier int64,
	value string,
	direct bool,
) error {
	if direct {
		return p.fillNodeDirect(x, backendNodeIdentifier, value)
	}

	return p.fillNodeInsertText(x, backendNodeIdentifier, value)
}
