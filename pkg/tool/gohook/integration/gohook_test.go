package integration

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/git/changed"
	"github.com/funtimecoding/soil/pkg/git/repository_tester"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gohook"
	"github.com/funtimecoding/soil/pkg/tool/gohook/configuration"
	"github.com/funtimecoding/soil/pkg/tool/gohook/constant"
	"github.com/funtimecoding/soil/pkg/tool/gohook/option"
	"path/filepath"
	"testing"
)

func TestPushRange(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write("pkg/a.go", "package a\n")
	repository_tester.Open(clone).Write("doc/x.md", "x\n")
	repository_tester.Open(clone).Commit(t.Context(), "work")
	r := changed.NewPush(t.Context(), clone)
	assert.False(t, r.All)
	assert.String(t, "origin/main..HEAD", r.String())
	assert.Strings(
		t,
		[]string{"doc/x.md", "pkg/a.go"},
		r.Files(t.Context(), clone),
	)
}

func TestPushRangeNothingToPush(t *testing.T) {
	clone := repository_tester.New(t).Clone
	r := changed.NewPush(t.Context(), clone)
	assert.Count(t, 0, r.Files(t.Context(), clone))
}

func TestStagedRange(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write("staged.go", "package s\n")
	repository_tester.Open(clone).Write("unstaged.go", "package u\n")
	repository_tester.Command(t.Context(), clone, "add", "staged.go")
	r := changed.NewStaged()
	assert.String(t, "staged files", r.String())
	assert.Strings(t, []string{"staged.go"}, r.Files(t.Context(), clone))
}

func TestHookRanges(t *testing.T) {
	clone := repository_tester.New(t).Clone
	assert.False(t, changed.NewHook(t.Context(), clone, "pre-push").All)
	assert.True(t, changed.NewHook(t.Context(), clone, "pre-commit").Staged)
	assert.True(t, changed.NewHook(t.Context(), clone, "post-merge").All)
	assert.String(t, "all files", changed.NewAll().String())
}

func TestExplicitRange(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write("one.go", "package one\n")
	repository_tester.Open(clone).Commit(t.Context(), "one")
	repository_tester.Open(clone).Write("two.go", "package two\n")
	repository_tester.Open(clone).Commit(t.Context(), "two")
	assert.Strings(
		t,
		[]string{"two.go"},
		changed.New("HEAD~1", "HEAD").Files(t.Context(), clone),
	)
}

func TestUpstreamWithoutTracking(t *testing.T) {
	root := t.TempDir()
	repository_tester.Command(
		t.Context(),
		root,
		"init",
		"--initial-branch=main",
		soil.CurrentDirectory,
	)
	assert.String(t, "", changed.Upstream(t.Context(), root))
	assert.True(t, changed.NewPush(t.Context(), root).All)
}

func TestInstallRefusesRedirectedHooksPath(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write(
		constant.RootFile,
		"pre-push:\n  - run: a\n",
	)
	repository_tester.Command(
		t.Context(),
		clone,
		"config",
		"core.hooksPath",
		"/dev/null",
	)
	assert.String(t, "/dev/null", git.HooksPath(t.Context(), clone))
	assert.Panic(
		t,
		func() { gohook.Install(t.Context(), configuration.Load(clone)) },
	)
}

func TestInstallAndUninstall(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write(
		constant.ToolFile,
		"pre-push:\n  - run: a\npre-commit:\n  - run: b\n",
	)
	c := configuration.Load(clone)
	foreign := filepath.Join(c.HooksDirectory(), "post-merge")
	repository_tester.Open(c.HooksDirectory()).Write(
		"post-merge",
		"#!/bin/sh\necho theirs\n",
	)
	gohook.Install(t.Context(), c)
	stub := filepath.Join(c.HooksDirectory(), "pre-push")
	assert.True(t, system.FileExists(stub))
	assert.True(
		t,
		system.FileExists(filepath.Join(c.HooksDirectory(), "pre-commit")),
	)
	assert.StringContains(
		t,
		"exec gohook run pre-push",
		system.MustReadFileUnsafe(stub),
	)
	assert.True(t, system.IsExecutable(stub))
	gohook.Uninstall(c)
	assert.False(t, system.FileExists(stub))
	assert.True(t, system.FileExists(foreign))
}

func TestRunPreCommitUsesStagedFiles(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write(
		constant.RootFile,
		`pre-commit:
  - paths: ['**/*.go']
    run: touch ran-go
  - paths: [doc/]
    run: touch ran-doc
`,
	)
	repository_tester.Open(clone).Write("a.go", "package a\n")
	repository_tester.Open(clone).Write("doc/x.md", "x\n")
	repository_tester.Command(t.Context(), clone, "add", "a.go")
	o := option.New()
	o.Hook = "pre-commit"
	gohook.Run(t.Context(), configuration.Load(clone), o)
	assert.True(t, system.FileExists(filepath.Join(clone, "ran-go")))
	assert.False(t, system.FileExists(filepath.Join(clone, "ran-doc")))
}

func TestRunCommitMessagePassesArgument(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write(
		constant.RootFile,
		"commit-msg:\n  - run: cp {1} seen-message\n",
	)
	repository_tester.Open(clone).Write("message.txt", "subject\n")
	o := option.New()
	o.Hook = "commit-msg"
	o.Arguments = []string{"message.txt"}
	gohook.Run(t.Context(), configuration.Load(clone), o)
	assert.String(
		t,
		"subject\n",
		system.MustReadFileUnsafe(filepath.Join(clone, "seen-message")),
	)
}

func TestUnstagedDetectsFixerOutput(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write("a.go", "package a\n")
	repository_tester.Open(clone).Commit(t.Context(), "add")
	assert.Count(t, 0, changed.Unstaged(t.Context(), clone))
	repository_tester.Open(clone).Write("a.go", "package a // fixed\n")
	assert.Strings(t, []string{"a.go"}, changed.Unstaged(t.Context(), clone))
}

func TestRunPrePushFiltersJobs(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write(
		constant.ToolFile,
		`pre-push:
  - paths: ['**/*.go']
    run: touch ran-go
  - paths: [strata/manifest/]
    run: touch ran-manifest
  - run: touch ran-always
`,
	)
	repository_tester.Open(clone).Write("pkg/a.go", "package a\n")
	repository_tester.Open(clone).Commit(t.Context(), "go change")
	o := option.New()
	o.Hook = "pre-push"
	gohook.Run(t.Context(), configuration.Load(clone), o)
	assert.True(t, system.FileExists(filepath.Join(clone, "ran-go")))
	assert.False(t, system.FileExists(filepath.Join(clone, "ran-manifest")))
	assert.True(t, system.FileExists(filepath.Join(clone, "ran-always")))
}

func TestRunExplicitRange(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write(
		constant.RootFile,
		"pre-push:\n  - paths: [doc/]\n    run: touch ran-doc\n",
	)
	repository_tester.Open(clone).Write("doc/x.md", "x\n")
	repository_tester.Open(clone).Commit(t.Context(), "doc")
	o := option.New()
	o.Hook = "pre-push"
	o.Base = "HEAD~1"
	o.Head = "HEAD"
	gohook.Run(t.Context(), configuration.Load(clone), o)
	assert.True(t, system.FileExists(filepath.Join(clone, "ran-doc")))
}

func TestRunHookWithoutJobs(t *testing.T) {
	clone := repository_tester.New(t).Clone
	repository_tester.Open(clone).Write(
		constant.RootFile,
		"pre-push:\n  - run: touch never\n",
	)
	o := option.New()
	o.Hook = "post-merge"
	gohook.Run(t.Context(), configuration.Load(clone), o)
	assert.False(t, system.FileExists(filepath.Join(clone, "never")))
}
