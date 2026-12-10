package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/claude_launch"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/unit/launch_tester"
	"path/filepath"
	"slices"
	"testing"
)

func TestLaunchPassesOverWrapperScript(t *testing.T) {
	o := launch_tester.New(t)
	l, e := claude_launch.New(
		nil,
		[]string{key_value.Equals(constant.PathEnvironment, o.Path)},
		false,
		func(string) string { return "" },
	)
	assert.FatalOnError(t, e)
	assert.String(t, o.Program, l.Program)
}

func TestLaunchRefusesWithoutProgram(t *testing.T) {
	o := launch_tester.New(t)
	_, e := claude_launch.New(
		nil,
		[]string{
			key_value.Equals(constant.PathEnvironment, filepath.Dir(o.Wrapper)),
		},
		false,
		func(string) string { return "" },
	)
	assert.True(t, validation.Is(e))
}

func TestLaunchRunsBash(t *testing.T) {
	o := launch_tester.New(t)
	l, e := claude_launch.New(
		[]string{"-c"},
		[]string{
			key_value.Equals(constant.PathEnvironment, o.Path),
			"SHELL=/bin/zsh",
		},
		false,
		func(string) string { return "" },
	)
	assert.FatalOnError(t, e)
	assert.True(
		t,
		slices.Contains(
			l.Environment,
			key_value.Equals(constant.ShellEnvironment, o.Shell),
		),
	)
	assert.False(t, slices.Contains(l.Environment, "SHELL=/bin/zsh"))
}

func TestLaunchReservesFreshName(t *testing.T) {
	o := launch_tester.New(t)
	asked := []string{}
	l, e := claude_launch.New(
		[]string{"--model", "opus"},
		[]string{
			key_value.Equals(constant.PathEnvironment, o.Path),
			"GOCLAUDE_NAME=Kilo",
		},
		false,
		func(resumed string) string {
			asked = append(asked, resumed)

			return "Alfa"
		},
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{""}, asked)
	assert.True(t, slices.Contains(l.Environment, "GOCLAUDE_NAME=Alfa"))
	assert.False(t, slices.Contains(l.Environment, "GOCLAUDE_NAME=Kilo"))
}

func TestLaunchResumeAsksForSessionsName(t *testing.T) {
	o := launch_tester.New(t)

	for _, arguments := range [][]string{
		{"--resume", "bravo"},
		{"--resume=bravo"},
		{"-r", "bravo"},
	} {
		asked := []string{}
		_, e := claude_launch.New(
			arguments,
			[]string{key_value.Equals(constant.PathEnvironment, o.Path)},
			false,
			func(resumed string) string {
				asked = append(asked, resumed)

				return "Alfa"
			},
		)
		assert.FatalOnError(t, e)
		assert.Strings(t, []string{"bravo"}, asked)
	}
}

func TestLaunchChosenConversationNamesNobody(t *testing.T) {
	o := launch_tester.New(t)

	for _, arguments := range [][]string{
		{"--resume"},
		{"--resume", "--model", "opus"},
		{"-c"},
		{"--continue"},
	} {
		l, e := claude_launch.New(
			arguments,
			[]string{
				key_value.Equals(constant.PathEnvironment, o.Path),
				"GOCLAUDE_NAME=Kilo",
			},
			false,
			func(string) string {
				t.Fatal("reserve asked for a conversation chosen after launch")

				return ""
			},
		)
		assert.FatalOnError(t, e)
		assert.False(t, slices.Contains(l.Environment, "GOCLAUDE_NAME=Kilo"))
	}
}

func TestLaunchAddsChannelOnlyAtTerminal(t *testing.T) {
	o := launch_tester.New(t)
	none := func(string) string { return "" }
	environment := []string{key_value.Equals(constant.PathEnvironment, o.Path)}
	at, e := claude_launch.New([]string{"-c"}, environment, true, none)
	assert.FatalOnError(t, e)
	assert.Strings(
		t,
		[]string{
			"--dangerously-load-development-channels",
			"server:goclaude-channel",
			"-c",
		},
		at.Arguments,
	)
	piped, f := claude_launch.New([]string{"-c"}, environment, false, none)
	assert.FatalOnError(t, f)
	assert.Strings(t, []string{"-c"}, piped.Arguments)
	printed, g := claude_launch.New(
		[]string{"-p", "hi"},
		environment,
		true,
		none,
	)
	assert.FatalOnError(t, g)
	assert.Strings(t, []string{"-p", "hi"}, printed.Arguments)
}

func TestLaunchCarriesITermProfile(t *testing.T) {
	o := launch_tester.New(t)
	l, e := claude_launch.New(
		[]string{"-c"},
		[]string{
			key_value.Equals(constant.PathEnvironment, o.Path),
			"GOCLAUDE_ITERM_PROFILE=LLM",
		},
		false,
		func(string) string { return "" },
	)
	assert.FatalOnError(t, e)
	assert.String(t, "LLM", l.Profile)
}
