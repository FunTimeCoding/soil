package cross_encoder

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/cross_encoder/model_session"
)

func (r *Reranker) Close() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.session != nil {
		model_session.Destroy(r.session)
		r.session = nil
	}

	if r.tokenizer != nil {
		errors.Panic(r.tokenizer.Close())
		r.tokenizer = nil
	}

	r.counterMutex.Lock()
	defer r.counterMutex.Unlock()

	if r.counter != nil {
		errors.Panic(r.counter.Close())
		r.counter = nil
	}

	return nil
}
