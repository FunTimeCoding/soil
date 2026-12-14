package module_cache

import (
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"path/filepath"
)

func (c *Cache) used() (map[string]bool, map[string]bool, error) {
	code := map[string]bool{}
	modules := map[string]bool{}

	if len(c.roots) == 0 {
		return nil, nil, not_configured.Format(constant.NoRootMessage)
	}

	for _, r := range c.roots {
		if e := readSum(
			filepath.Join(r, goModConstant.SumFile),
			code,
			modules,
		); e != nil {
			return nil, nil, e
		}

		if e := readToolchain(
			filepath.Join(r, goModConstant.ModFile),
			code,
		); e != nil {
			return nil, nil, e
		}
	}

	return code, modules, nil
}
