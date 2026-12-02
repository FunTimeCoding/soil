package backup

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"io/fs"
	"os"
)

func (s *Service) StoreSize(instance string) (int64, error) {
	i, e := s.find(instance)

	if e != nil {
		return 0, e
	}

	var result int64

	for _, path := range []string{
		i.Path,
		join.Empty(i.Path, constant.WalSuffix),
	} {
		v, f := os.Stat(path)

		if errors.Is(f, fs.ErrNotExist) {
			continue
		}

		if f != nil {
			return 0, f
		}

		result += v.Size()
	}

	return result, nil
}
