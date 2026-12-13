package protocol

import "context"

func (p *Protocol) Resource(
	x context.Context,
	locator string,
) ([]byte, error) {
	return run(x, p, resourceContent(locator))
}
