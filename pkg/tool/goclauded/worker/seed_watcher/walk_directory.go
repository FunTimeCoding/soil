package seed_watcher

import (
	"context"
	"crypto/sha256"
	"fmt"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/scanned_file"
	"os"
	"path/filepath"
	"strings"
)

func (w *Watcher) walkDirectory(y context.Context) []scanned_file.File {
	times, dirty := w.gitTimes(y)
	var result []scanned_file.File
	errors.Panic(
		filepath.Walk(
			w.seedDirectory,
			func(
				path string,
				i os.FileInfo,
				e error,
			) error {
				if e != nil {
					return nil
				}

				if i.IsDir() {
					return nil
				}

				if !strings.HasSuffix(path, soil.MarkdownExtension) {
					return nil
				}

				b, f := os.ReadFile(path)

				if f != nil {
					return nil
				}

				relative, g := filepath.Rel(w.seedDirectory, path)

				if g != nil {
					return nil
				}

				modifyTime := i.ModTime()

				if t, okay := times[relative]; okay && !dirty[relative] {
					modifyTime = t
				}

				result = append(
					result,
					scanned_file.File{
						Name: strings.TrimSuffix(
							filepath.Base(path),
							soil.MarkdownExtension,
						),
						Path:        relative,
						ContentHash: fmt.Sprintf("%x", sha256.Sum256(b)),
						Content:     string(b),
						ModifyTime:  modifyTime,
					},
				)

				return nil
			},
		),
	)

	return result
}
