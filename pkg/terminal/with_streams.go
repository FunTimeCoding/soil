package terminal

import "io"

func WithStreams(
	output io.Writer,
	failure io.Writer,
	exit func(int),
) Option {
	return func(t *Terminal) {
		t.output = output
		t.failure = failure
		t.exit = exit
	}
}
