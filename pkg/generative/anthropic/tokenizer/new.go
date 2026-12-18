package tokenizer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/tokenizer/trie"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/tokenizer/vocabulary"
)

func New(
	x context.Context,
	home string,
) (*Encoder, error) {
	v, e := vocabulary.Load(x, home)

	if e != nil {
		return nil, e
	}

	t := trie.New()

	for _, token := range v.Verified {
		t.Insert(token)
	}

	return &Encoder{trie: t}, nil
}
