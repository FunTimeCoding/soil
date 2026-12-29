package web

import (
	"context"
	"example/pkg/fetcher"
	"example/pkg/store"
)

func Serve(x context.Context, f *fetcher.Fetcher) []string {
	return f.Fetch([]string{f.Pair()})
}

func Renamed(ctx context.Context) string {
	return store.Load("renamed")
}
