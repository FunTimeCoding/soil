package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/types/service"
	"path/filepath"
	"strings"
)

func (c *Client) launchServices(x context.Context) ([]*service.Service, error) {
	list, e := listing(x, constant.Launchctl, constant.LaunchctlList)

	if e != nil {
		return nil, e
	}

	loaded := ParseLaunchctl(list)
	var result []*service.Service

	for _, directory := range []string{
		constant.LaunchDaemonDirectory,
		constant.LaunchAgentDirectory,
		c.userAgents,
	} {
		if !system.DirectoryExists(directory) {
			continue
		}

		for _, name := range system.ExtensionFiles(
			directory,
			constant.PropertyListExtension,
		) {
			label := strings.TrimSuffix(
				filepath.Base(name),
				constant.PropertyListExtension,
			)
			current, okay := loaded[label]

			if !okay {
				current = constant.ServiceStopped
			}

			result = append(
				result,
				service.New(
					label,
					current,
					constant.ServiceOriginLocal,
					directory,
					"",
					"",
					true,
				),
			)
		}
	}

	return result, nil
}
