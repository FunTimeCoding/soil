package use

import "example/shelf"

func Names() []string {
	return append(shelf.ListOf(nil), shelf.ListOf(nil)...)
}

func Find(f shelf.Finder) *shelf.Entry {
	return f.EntryByName("x")
}
