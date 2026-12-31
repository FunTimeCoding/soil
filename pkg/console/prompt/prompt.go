package prompt

import (
	"bufio"
	"io"
)

type Prompt struct {
	input  *bufio.Reader
	output io.Writer
	closer io.Closer
}
