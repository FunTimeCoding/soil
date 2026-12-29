package store_test

import (
	"example/pkg/store"
	"testing"
)

func text() string {
	return store.Load("outside")
}

func TestText(t *testing.T) {
	text()
}
