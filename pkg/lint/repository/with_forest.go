package repository

import "github.com/funtimecoding/soil/pkg/vfs/warm_forest"

func WithForest(trees *warm_forest.Forest) Option {
	return func(r *Repository) {
		r.trees = trees
	}
}
