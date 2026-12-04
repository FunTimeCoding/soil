package origin_tester

import (
	"github.com/go-git/go-git/v5"
	"testing"
)

type Origin struct {
	Directory  string
	repository *git.Repository
	t          *testing.T
}
