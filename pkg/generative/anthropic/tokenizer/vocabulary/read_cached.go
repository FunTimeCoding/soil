package vocabulary

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func readCached(home string) ([]byte, error) {
	return system.ReadBytes(
		cacheDirectory(home),
		constant.AnthropicVocabularyFile,
	)
}
