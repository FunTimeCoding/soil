package prompt

import (
	"bufio"
	"io"
)

func New(
	input io.Reader,
	output io.Writer,
	closer io.Closer,
) *Prompt {
	return &Prompt{
		input:  bufio.NewReader(input),
		output: output,
		closer: closer,
	}
}
