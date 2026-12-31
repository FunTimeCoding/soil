package module_cache

import (
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"time"
)

func New(
	directory string,
	roots []string,
) *Cache {
	return &Cache{
		directory: directory,
		roots:     roots,
		age:       constant.DefaultAge,
		now:       time.Now,
	}
}
