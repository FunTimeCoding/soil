package probe

import (
	"context"
	"testing"
)

func TestAsk(t *testing.T) {
	if Ask(context.Background()) != nil {
		t.Fatal("asked")
	}
}
