package cross_encoder

import (
	"github.com/amikos-tech/pure-tokenizers"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/count_tokenizer"
)

func (r *Reranker) Count(text string) int {
	r.counterMutex.Lock()
	defer r.counterMutex.Unlock()
	result, e := r.counter.Encode(
		count_tokenizer.Valid(text),
		tokenizers.WithAddSpecialTokens(),
	)
	errors.Panic(e)

	return len(result.IDs) - r.singleSpecials
}
