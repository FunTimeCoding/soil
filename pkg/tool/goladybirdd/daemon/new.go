package daemon

import (
	"context"
	"crypto/rand"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/navigation_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/tab_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/option"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/browser"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/cleaner"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/store"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/web"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/worker/reply_consumer"
	"time"
)

func New(
	x context.Context,
	o *option.Ladybird,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	n := notifier.New()
	v := whitelist.New(store.New(d), profileDatabase(o.ProfilePath), n)
	cleanProfile(x, v, l, r)
	w := navigation_tracker.New(
		constant.NavigationWindow,
		constant.NavigationLimit,
	)
	m := tab_tracker.New(o.CleanDelay, time.Now)
	messages := make(chan *message.Reply, constant.CredentialQueue)
	blocked := make(chan *message.Reply, constant.BlockedQueue)
	p := ladybird_option.New()
	p.Event = dispatch(w, m, messages, blocked)
	p.Events = append(
		navigation_tracker.Events(),
		browserConstant.LadybirdDestroyedEvent,
		browserConstant.LadybirdRequestEvent,
	)
	secret := ""

	if o.Credential != nil {
		secret = rand.Text()[:constant.CredentialSecret]
		p.Events = append(p.Events, browserConstant.LadybirdMessageEvent)
		p.Preloads = append(p.Preloads, credentialPreload(secret))
	}

	c := o.Client(p)
	g := peer.New(constant.LadybirdPeer, c.Address(), c, l, r)
	k := cleaner.New(c, g, v, m)
	result := &Daemon{
		database:  d,
		client:    c,
		guard:     g,
		browser:   browser.New(c, g, w, o.DownloadDirectory),
		whitelist: v,
		web:       web.New(v, n, r),
		blanks:    reply_consumer.New(blocked, k.AnswerBlocked, l, r),
		sweeper: operation_clock.New(
			constant.SweepClock,
			k.Sweep,
			l,
			r,
			constant.SweepInterval,
		),
		watcher: operation_clock.New(
			constant.WatchClock,
			v.Watch,
			l,
			r,
			constant.ProfileWatchInterval),
	}
	result.modelContext = model_context.New(result.browser, r, t, l)

	if o.Credential != nil {
		result.connectCredential(o, secret, messages, l, r)
	}

	return result
}
