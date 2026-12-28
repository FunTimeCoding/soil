//go:build windows

package windows_service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/windows_service/constant"
	"golang.org/x/sys/windows/svc"
	"os"
	"path/filepath"
	"strings"
)

func Run(body func(context.Context)) bool {
	service, e := svc.IsWindowsService()
	errors.Panic(e)

	if !service {
		return false
	}

	program, f := os.Executable()
	errors.Panic(f)
	stem := strings.TrimSuffix(program, constant.ProgramExtension)
	errors.Panic(openLog(stem))
	errors.Panic(environment.Load(join.Empty(stem, constant.SettingExtension)))
	errors.Panic(svc.Run(filepath.Base(stem), New(body)))

	return true
}
