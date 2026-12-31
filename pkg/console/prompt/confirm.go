package prompt

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"strings"
)

func (p *Prompt) Confirm(question string) bool {
	_, e := fmt.Fprintf(p.output, "%s [y/N]: ", question)
	errors.Panic(e)
	answer, f := p.input.ReadString('\n')

	if f != nil && !errors.Is(f, io.EOF) {
		errors.Panic(f)
	}

	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true
	default:
		return false
	}
}
