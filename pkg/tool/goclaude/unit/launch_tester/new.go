package launch_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	wrapper, program, shell := t.TempDir(), t.TempDir(), t.TempDir()
	write := func(
		directory string,
		name string,
		content string,
	) string {
		path := filepath.Join(directory, name)
		assert.FatalOnError(t, os.WriteFile(path, []byte(content), 0o755))

		return path
	}

	return &Tester{
		Path: strings.Join(
			[]string{wrapper, program, shell},
			string(os.PathListSeparator),
		),
		Wrapper: write(
			wrapper,
			constant.ClaudeProgram,
			"#!/bin/sh\nexec goclaude claude \"$@\"\n",
		),
		Program: write(program, constant.ClaudeProgram, "\x7fELF compiled"),
		Shell:   write(shell, constant.BashProgram, "\x7fELF compiled"),
	}
}
