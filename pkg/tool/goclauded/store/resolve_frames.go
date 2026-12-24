package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_frame"
	"gorm.io/gorm"
)

func resolveFrames(
	d *gorm.DB,
	session string,
	names []string,
) ([]*decision_frame.Frame, error) {
	var result []*decision_frame.Frame

	for _, v := range names {
		f := decision_frame.New(session, v)

		if e := d.Where(
			"session = ? AND name = ?",
			session,
			v,
		).FirstOrCreate(f).Error; e != nil {
			return nil, e
		}

		result = append(result, f)
	}

	return result, nil
}
