package repository_tester

import (
	"context"
	"slices"
)

func Identified(
	x context.Context,
	directory string,
	arguments ...string,
) string {
	return Command(
		x,
		directory,
		slices.Concat(
			[]string{
				"-c",
				"user.name=alfa",
				"-c",
				"user.email=alfa@example.org",
			},
			arguments,
		)...,
	)
}
