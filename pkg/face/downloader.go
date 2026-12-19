package face

import "context"

type Downloader interface {
	Download(
		x context.Context,
		link string,
	) (string, error)
	Begin(
		x context.Context,
		link string,
	) Process
}
