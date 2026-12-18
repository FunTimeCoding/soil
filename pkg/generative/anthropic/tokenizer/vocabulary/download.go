package vocabulary

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/web/file_download"
)

func download(
	x context.Context,
	home string,
) ([]byte, error) {
	if e := file_download.New(constant.AnthropicVocabularyLink).Write(
		x,
		cacheDirectory(home),
		constant.AnthropicVocabularyFile,
	); e != nil {
		return nil, fmt.Errorf("download vocabulary: %w", e)
	}

	return readCached(home)
}
