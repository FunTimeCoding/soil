package face

import (
	"context"
	"time"
)

type TimeMachineClient interface {
	BackupActive(x context.Context) (bool, error)
	References(x context.Context) ([]time.Time, error)
	Snapshots(x context.Context) ([]time.Time, error)
	DeleteSnapshot(x context.Context, snapshot time.Time) error
}
