package cross_encoder

import (
	"github.com/amikos-tech/pure-tokenizers"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/cross_encoder/model_session"
	"sync"
)

type Reranker struct {
	name           string
	sequenceLength int
	tokenizer      *tokenizers.Tokenizer
	counter        *tokenizers.Tokenizer
	pairSpecials   int
	singleSpecials int
	session        *model_session.Session
	mutex          sync.Mutex
	counterMutex   sync.Mutex
}
