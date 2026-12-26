package probe

import (
	"context"
	"testing"
)

type tester struct {
	t *testing.T
}

func (o *tester) ask() error {
	return Ask(context.Background())
}

func TestAsk(t *testing.T) {
	if Ask(context.Background()) != nil {
		t.Fatal("asked")
	}

	o := &tester{t: t}

	if o.ask() != nil {
		t.Fatal("asked")
	}

	if Ask(context.Background()) != nil {
		t.Fatal("asked again")
	}
}
