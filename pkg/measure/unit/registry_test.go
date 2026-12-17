package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/measure/language"
	"github.com/funtimecoding/soil/pkg/measure/registry"
	"github.com/funtimecoding/soil/pkg/measure/types/language_query"
	"testing"
)

func TestByPathSuffixBeatsExtension(t *testing.T) {
	r := registry.NewDefault()
	assert.String(
		t,
		"Go Test",
		r.Language(language_query.New().Path("pkg/alfa/bravo_test.go")).Name,
	)
	assert.String(
		t,
		"Go",
		r.Language(language_query.New().Path("pkg/alfa/bravo.go")).Name,
	)
}

func TestByPathFilename(t *testing.T) {
	r := registry.NewDefault()
	assert.String(
		t,
		"Makefile",
		r.Language(language_query.New().Path("charlie/Makefile")).Name,
	)
	assert.String(
		t,
		"Makefile",
		r.Language(language_query.New().Path("charlie/rules.mk")).Name,
	)
}

func TestByPathUnknown(t *testing.T) {
	r := registry.NewDefault()
	assert.Nil(t, r.Language(language_query.New().Path("delta.unknown")))
	assert.Nil(t, r.Language(language_query.New().Path("noextension")))
}

func TestByShebang(t *testing.T) {
	r := registry.New(
		language.New("Shell").WithShebang("sh", "bash"),
		language.New("Python").WithShebang("python"),
	)
	assert.String(
		t,
		"Shell",
		r.Language(language_query.New().Shebang("#!/bin/sh")).Name,
	)
	assert.String(
		t,
		"Shell",
		r.Language(language_query.New().Shebang("#! /usr/bin/env bash")).Name,
	)
	assert.String(
		t,
		"Python",
		r.Language(language_query.New().Shebang("#!/usr/bin/env python3.12")).Name,
	)
	assert.Nil(t, r.Language(language_query.New().Shebang("#!/usr/bin/env")))
	assert.Nil(t, r.Language(language_query.New().Shebang("package main")))
}

func TestByName(t *testing.T) {
	r := registry.NewDefault()
	assert.String(
		t,
		"Go Test",
		r.Language(language_query.New().Name("go test")).Name,
	)
	assert.Nil(t, r.Language(language_query.New().Name("cobol")))
}
