package card

import "maragu.dev/gomponents"

func (c *Card) Emblem(text string) *Card {
	if text == "" {
		c.emblem = nil

		return c
	}

	c.emblem = gomponents.Text(text)

	return c
}
