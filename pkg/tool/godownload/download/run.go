package download

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/console"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/gitlab"
	gitlabConstant "github.com/funtimecoding/soil/pkg/gitlab/constant"
	"github.com/funtimecoding/soil/pkg/gitlab/packages"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/join"
	"github.com/funtimecoding/soil/pkg/tool/common"
	"github.com/funtimecoding/soil/pkg/tool/godownload/constant"
	"github.com/funtimecoding/soil/pkg/tool/godownload/download/option"
	"github.com/funtimecoding/soil/pkg/web/file_download"
	library "gitlab.com/gitlab-org/api/client-go/v3"
	"path/filepath"
)

func Run(o *option.Download) error {
	if e := validate(o); e != nil {
		return e
	}

	g := gitlab.New(o.Host, o.Token)
	defer g.Close()
	x := context.Background()
	project, e := common.FindProject(x, g, o.Owner, o.Repository)

	if e != nil {
		return e
	}

	filtered := packages.FilterByName(
		g.MustPackages(x, project.Identifier, false),
		o.Package,
	)
	var p *library.Package

	if o.PackageVersion == soil.LatestVersion {
		p = packages.FindLatest(filtered)
	} else {
		p = packages.FindVersionOrLatest(filtered, o.PackageVersion)
	}

	if p == nil {
		return fmt.Errorf("package not found: %s", o.Package)
	}

	if o.PackageVersion != soil.LatestVersion &&
		p.Version != o.PackageVersion {
		errors.Warning("version %s not found, using latest\n", o.PackageVersion)
	}

	f := packages.SystemMatchingFile(
		g.MustPackageFiles(x, project.Identifier, p.ID),
	)

	if f == nil {
		return fmt.Errorf("architecture and system match not found")
	}

	binary := filepath.Join(o.Directory, o.Package)
	archive := filepath.Join(o.Directory, f.FileName)

	if !system.FileExists(binary) {
		if !system.FileExists(archive) {
			if h := file_download.New(
				packages.Link(o.Host, project, p, f, o.Verbose),
			).WithHeader(
				gitlabConstant.PrivateTokenHeader,
				o.Token,
			).Write(o.Directory, f.FileName); h != nil {
				return h
			}
		}

		system.ExtractZip(archive, o.Directory)
		system.DeleteFile(archive)
	} else {
		console.Format("file already exists: %s\n", o.Package)
	}

	system.Executable(binary)

	if o.Output != constant.DefaultOutput {
		system.Move(binary, join.Absolute(o.Output, o.Package))
	}

	return nil
}
