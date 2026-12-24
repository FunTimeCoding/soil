package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	vulnerabilityConstant "github.com/funtimecoding/soil/pkg/vulnerability/constant"
	"github.com/funtimecoding/soil/pkg/vulnerability/debian"
	"github.com/funtimecoding/soil/pkg/vulnerability/face"
	"github.com/funtimecoding/soil/pkg/vulnerability/national_database"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"time"
)

func New() *Security {
	return &Security{
		SnapshotMaximumAge: constant.SnapshotMaximumAge,
		TrackerMaximumAge:  constant.TrackerMaximumAge,
		Clock:              time.Now,
		NationalDatabase: func() face.NationalDatabase {
			return national_database.NewEnvironment()
		},
		SecurityTracker: func() face.SecurityTracker {
			return debian.New()
		},
		ExtendedTracker: func() face.SecurityTracker {
			return debian.New(
				debian.WithBase(
					locator.New(vulnerabilityConstant.FreexianHost).Base(
						vulnerabilityConstant.FreexianBase,
					),
				),
			)
		},
	}
}
