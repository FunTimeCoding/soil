package environment

import (
	"github.com/funtimecoding/soil/pkg/integers"
	"os"
)

func FallbackInteger(
	name string,
	fallback int,
) int {
	result := os.Getenv(name)

	if result == "" {
		return fallback
	}

	return integers.MustParse(result)
}
