package history_tool

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/time/window"
	"time"
)

func historyWindow(
	start string,
	end string,
) (*window.Window, error) {
	result := window.Whole()

	if start != "" {
		t, e := time.Parse(time.RFC3339, start)

		if e != nil {
			return nil, validation.New("start is not RFC3339: %s", start)
		}

		result.WithStart(t)
	}

	if end != "" {
		t, e := time.Parse(time.RFC3339, end)

		if e != nil {
			return nil, validation.New("end is not RFC3339: %s", end)
		}

		result.WithEnd(t)
	}

	return result, nil
}
