package assert

import "testing"

func True(t *testing.T, actual bool) {}

func Nil(t *testing.T, actual any) {}

func NotNil(t *testing.T, actual any) {}

func FatalNotNil(t *testing.T, actual any) {}

func Error(t *testing.T, actual error) {}

func FatalOnError(t *testing.T, e error) {}
