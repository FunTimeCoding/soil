package claude_launch

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
)

func New(
	arguments []string,
	environment []string,
	terminal bool,
	reserve func(resumed string) string,
) (*Launch, error) {
	path := value(environment, constant.PathEnvironment)
	program := Program(path, constant.ClaudeProgram)

	if program == "" {
		return nil, validation.New(constant.ClaudeNotFound)
	}

	e := without(environment, constant.NameEnvironment)

	if shell := Program(path, constant.BashProgram); shell != "" {
		e = append(
			without(e, constant.ShellEnvironment),
			key_value.Equals(constant.ShellEnvironment, shell),
		)
	}

	if resumed, named := resumption(arguments); named {
		if name := reserve(resumed); name != "" {
			e = append(e, key_value.Equals(constant.NameEnvironment, name))
		}
	}

	a := arguments

	if terminal && !printMode(arguments) {
		a = append([]string{constant.ChannelFlag, constant.ChannelServer}, a...)
	}

	return &Launch{
		Program:     program,
		Arguments:   a,
		Environment: e,
		Profile:     value(environment, constant.ITermProfileEnvironment),
	}, nil
}
