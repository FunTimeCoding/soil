package instrument

import "github.com/getsentry/sentry-go"

func (i *Instrument) Hub() *sentry.Hub {
	return i.reporter.Hub()
}
