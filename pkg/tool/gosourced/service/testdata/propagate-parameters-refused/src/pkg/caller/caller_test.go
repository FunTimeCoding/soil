package caller

import (
	"example/pkg/target"
	"testing"
)

func TestRead(t *testing.T) {
	target.Read("test")
}
