package protocol

import (
	"context"
	"os"
)

func (p *Protocol) Save(
	x context.Context,
	locator string,
	path string,
) error {
	b, e := p.Resource(x, locator)

	if e != nil {
		return e
	}

	return os.WriteFile(path, b, 0644)
}
