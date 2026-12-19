package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/utilization"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"time"
)

func Utilization(x context.Context) {
	if !utilization.Supported() {
		console.Line("credential storage is not supported on this platform")

		return
	}

	c := utilization.ReadCredential(x, system.Home())

	if c == nil {
		console.Line("no credential found")

		return
	}

	console.Format(
		"Subscription: %s  Tier: %s  Expires: %s\n",
		c.SubscriptionType,
		c.RateLimitTier,
		c.ExpireTime.Local().Format(time.RFC3339),
	)

	if c.Expired(time.Now()) {
		console.Line("credential expired")

		return
	}

	u := utilization.New(locator.New(constant.AnthropicServiceHost))
	defer u.Close()
	r, e := u.Read(x, c.AccessToken)

	if e != nil {
		console.Format("no utilization data: %s\n", e)

		return
	}

	if r.SessionSeen {
		console.Format(
			"Session %d%%  resets %s\n",
			r.SessionPercent,
			r.SessionReset.Local().Format(time.RFC3339),
		)
	}

	console.Format(
		"Weekly  %d%%  resets %s\n",
		r.WeeklyPercent,
		r.WeeklyReset.Local().Format(time.RFC3339),
	)

	if !r.FableSeen {
		console.Line("Fable   not reported")

		return
	}

	if r.FableReset.IsZero() {
		console.Format("Fable   %d%%  never used\n", r.FablePercent)

		return
	}

	console.Format(
		"Fable   %d%%  resets %s\n",
		r.FablePercent,
		r.FableReset.Local().Format(time.RFC3339),
	)
}
