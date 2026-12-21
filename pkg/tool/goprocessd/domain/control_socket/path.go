package control_socket

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
)

func Path(
	home string,
	procfilePath string,
) string {
	hash := sha256.Sum256([]byte(filepath.Dir(procfilePath)))
	name := fmt.Sprintf("%x", hash[:8])

	return filepath.Join(directory(home), fmt.Sprintf("%s.sock", name))
}
