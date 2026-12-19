package main

import (
	"context"
	brave "github.com/funtimecoding/soil/pkg/brave/example"
	chromium "github.com/funtimecoding/soil/pkg/browser/chromium/example"
	"github.com/funtimecoding/soil/pkg/browser/chromium/example/frame_probe"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/site/example"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			example.Dump(x)

			if false {
				frame_probe.FrameProbe(x)
				chromium.Tab(x)
				brave.BookmarkSearch()
				brave.BookmarkNode()
				brave.BookmarkFile()
				brave.Extract(x)
				brave.Open(x)
				brave.Send(x)
				brave.Profile(x)
				chromium.Tabs(x)
				chromium.Tab(x)
				chromium.Open(x)
			}
		},
	)
}
