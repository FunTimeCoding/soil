package mock_shell

import "io"

func New(output io.Writer) *Shell {
	return &Shell{output: output}
}
