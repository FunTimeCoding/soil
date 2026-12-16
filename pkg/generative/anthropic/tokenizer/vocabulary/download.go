package vocabulary

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/web/file_download"
)

func download(home string) ([]byte, error) {
	if e := file_download.New(constant.AnthropicVocabularyLink).Write(
		cacheDirectory(home),
		constant.AnthropicVocabularyFile,
	); e != nil {
		return nil, fmt.Errorf("download vocabulary: %w", e)
	}

	return readCached(home)
}
