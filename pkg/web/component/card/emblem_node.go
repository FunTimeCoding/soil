package card

import "maragu.dev/gomponents"

func (c *Card) EmblemNode(n gomponents.Node) *Card {
	c.emblem = n

	return c
}
