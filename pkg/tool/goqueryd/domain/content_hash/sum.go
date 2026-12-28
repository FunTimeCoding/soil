package content_hash

import (
	"crypto/sha256"
	"encoding/hex"
)

func Sum(content string) string {
	h := sha256.Sum256([]byte(content))

	return hex.EncodeToString(h[:])
}
