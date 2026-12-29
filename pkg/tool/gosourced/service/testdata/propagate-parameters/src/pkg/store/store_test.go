package store

import "testing"

func check(t *testing.T) string {
	return Load("check")
}

func TestLoad(t *testing.T) {
	check(t)
}
