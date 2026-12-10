package policy

import (
	"mvdan.cc/sh/v3/syntax"
	"path/filepath"
)

func (w *Walk) trusted(word *syntax.Word) bool {
	target, okay := w.resolve(word)

	if !okay || target == "" || w.base == "" {
		return false
	}

	if !filepath.IsAbs(target) {
		target = filepath.Join(w.base, target)
	}

	settled, okay := settle(target)

	return okay && (settled == w.base || w.inRepository(settled))
}
