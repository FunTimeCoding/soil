package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/console"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/strings/split/key_value"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/join"
	"strings"
)

func Tabs(x context.Context) {
	c := chromium.NewEnvironment()
	c.Start(x)
	defer c.Close()

	for _, t := range c.MustTabs(x) {
		if t.Type != constant.ChromiumPageTabType {
			continue
		}

		if !strings.HasSuffix(t.Locator, soil.GraphicExtension) {
			continue
		}

		name, _ := key_value.Space(t.Title)
		console.Format("%s %s\n", name, t.Locator)
		p := join.Absolute(system.Home(), systemConstant.DownloadsPath, name)

		if !system.FileExists(p) {
			page := protocol.NewIdentifier(c, t.Identifier)

			if page.NeedReload(x, t.Locator) {
				c.Activate(x, t.Identifier)
			}

			page.MustSave(x, t.Locator, p)
		} else {
			console.Line("  Exists")
		}
	}
}
