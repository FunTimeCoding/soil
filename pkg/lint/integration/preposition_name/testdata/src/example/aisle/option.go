package aisle

import (
	"context"
	"net/http"
)

type Option func(*Crate)

func WithShelfLabel(label string) Option {
	return func(c *Crate) { c.Labels = append(c.Labels, label) }
}

func (c *Crate) WithOpen(open bool) *Crate {
	c.Open = open

	return c
}

func (c *Crate) WithLabelText(text string) (*Crate, error) {
	c.Labels = append(c.Labels, text)

	return c, nil
}

func WithAisle(x context.Context) context.Context {
	return x
}

func WithCrate(q *http.Request) *http.Request {
	return q
}

func (c *Crate) WithCount(count int) int {
	return count + len(c.Labels)
}

type Stacker interface {
	WithDepth(depth int) Stacker
}

func (c *Crate) WithDepth(depth int) Stacker {
	c.Open = depth > 0

	return c
}
