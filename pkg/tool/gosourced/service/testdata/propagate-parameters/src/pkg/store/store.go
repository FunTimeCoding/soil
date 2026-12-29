package store

import "example/pkg/target"

func Load(name string) string {
	return load(name)
}

func load(name string) string {
	return target.Read(name)
}

func Loop(count int) string {
	if count == 0 {
		return target.Read("loop")
	}

	return Loop(count - 1)
}
