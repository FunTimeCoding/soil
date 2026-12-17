package goquery

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
)

func printPreview(
	x context.Context,
	c face.Client,
	t *terminal.Terminal,
	name string,
	body string,
) int {
	p, e := c.PostChunk(
		x,
		client.PostChunkJSONRequestBody{Path: name, Body: body},
	)
	t.EmitDone(e)
	printPreviewSections(t, p.Sections, p.TokenLimit)
	t.Line("windows")
	over := 0

	for _, k := range p.Chunks {
		over += printPreviewChunk(t, k, p.TokenLimit, p.EmbedTokenLimit)
	}

	t.Line()
	t.Line(
		fmt.Sprintf(
			"%d chunks, %d over %d tokens (%s, window %d) or the embedder's %d",
			len(p.Chunks),
			over,
			p.TokenLimit,
			p.Model,
			p.Window,
			p.EmbedTokenLimit,
		),
	)

	return over
}
