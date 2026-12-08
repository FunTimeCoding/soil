package protocol

import "os"

func (p *Protocol) Save(
	locator string,
	path string,
) error {
	b, e := p.Resource(locator)

	if e != nil {
		return e
	}

	return os.WriteFile(path, b, 0644)
}
