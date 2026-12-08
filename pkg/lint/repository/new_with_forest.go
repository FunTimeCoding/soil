package repository

import (
	"github.com/funtimecoding/soil/pkg/lint/repository/declaration_set"
	"github.com/funtimecoding/soil/pkg/lint/types/sibling_walk"
	"github.com/funtimecoding/soil/pkg/markup/heading"
	"github.com/funtimecoding/soil/pkg/vfs"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"io/fs"
)

func NewWithForest(
	root string,
	files fs.FS,
	trees *warm_forest.Forest,
) *Repository {
	result := &Repository{
		Root:           root,
		Files:          files,
		Paths:          vfs.Files(files),
		trees:          trees,
		contents:       map[string][]string{},
		routes:         map[string][]string{},
		headings:       map[string][]*heading.Heading{},
		missing:        map[string]bool{},
		declarations:   map[string]*declaration_set.Set{},
		siblingIgnored: map[string]func(string) bool{},
		siblingWalks:   map[string]*sibling_walk.Walk{},
		siblingContent: map[string]string{},
	}
	result.Scope = result.Paths
	result.ignored = trees.Tree(result.Root).IgnoreMatcher()
	result.Modules = modulePaths(result.Root)
	result.Siblings = siblingCheckouts(result.Root, result.Modules)

	for _, sibling := range result.Siblings {
		result.Modules = append(
			result.Modules,
			modulePaths(result.Absolute(sibling))...,
		)
		result.siblingIgnored[sibling] = trees.Tree(
			result.Absolute(sibling),
		).IgnoreMatcher()
	}

	result.ImplicitBases = implicitBases(result)

	return result
}
