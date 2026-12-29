package fetcher

import "example/pkg/store"

type Fetcher struct{}

func each(names []string, visit func(string)) {
	for _, n := range names {
		visit(n)
	}
}

func (f *Fetcher) Fetch(names []string) []string {
	var result []string
	each(names, func(n string) {
		result = append(result, store.Load(n))
	})

	return result
}

func (f *Fetcher) Pair() string {
	return store.Load("a") + store.Load("b")
}
