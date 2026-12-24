package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event_metadata"
	"gorm.io/gorm"
)

func writeEventMetadata(
	d *gorm.DB,
	eventIdentifier uint,
	metadata map[string]string,
) error {
	for key, value := range metadata {
		if e := d.Create(
			event_metadata.New(eventIdentifier, key, value),
		).Error; e != nil {
			return e
		}
	}

	return nil
}
