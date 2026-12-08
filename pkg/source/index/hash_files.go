package index

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"slices"
)

func hashFiles(
	files []string,
	sum func(string) ([32]byte, bool),
) string {
	sorted := slices.Sorted(slices.Values(files))
	h := sha256.New()

	for _, f := range sorted {
		v, okay := sum(f)

		if !okay {
			continue
		}

		h.Write([]byte(filepath.Base(f)))
		h.Write([]byte{0})
		h.Write(v[:])
	}

	return hex.EncodeToString(h.Sum(nil))
}
