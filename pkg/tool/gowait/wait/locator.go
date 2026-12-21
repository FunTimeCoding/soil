package wait

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gowait/constant"
	"github.com/funtimecoding/soil/pkg/tool/gowait/wait/option"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"io"
	"net/http"
	"strings"
	"time"
)

func Locator(
	x context.Context,
	o *option.Wait,
) error {
	if o.Contains == "" {
		return fmt.Errorf("flag empty: contains")
	}

	x, cancel := context.WithTimeout(x, o.Timeout)
	defer cancel()
	p := stall_client.New().Timeout(constant.RequestTimeout).Build()
	defer p.Close()
	c := requester.New(locator.NewOrigin(o.Locator)).WithClient(
		p.ExchangeClient(),
	)
	defer c.Close()
	attempt := 0

	for {
		attempt++

		if o.Verbose {
			console.Format("%s %d\n", o.Locator, attempt)
		}

		result, doFail := c.Exchange(x, request.Absolute(o.Locator))

		if doFail != nil {
			if o.Verbose {
				console.Format("Do fail: %v\n", doFail)
			}
		} else {
			body, readFail := io.ReadAll(result.Body)
			errors.LogClose(result.Body)

			if readFail != nil {
				if o.Verbose {
					console.Format("Read fail: %v\n", readFail)
				}
			} else if result.StatusCode == http.StatusOK {
				content := string(body)

				if o.Verbose {
					console.Format("Response: %s\n", content)
				}

				if strings.Contains(content, o.Contains) {
					console.Line("Found")

					return nil
				}
			} else if o.Verbose {
				console.Format("Status: %d\n", result.StatusCode)
			}
		}

		select {
		case <-x.Done():
			if errors.Canceled(x.Err()) {
				return x.Err()
			}

			panic("timeout")
		case <-time.After(constant.Interval):
			// pass
		}
	}
}
