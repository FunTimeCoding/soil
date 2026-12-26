package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/lifecycle/constant"
	"github.com/funtimecoding/soil/pkg/lifecycle/unit/stream_tester"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestQuietStreamDeliversLatePush(t *testing.T) {
	for _, secure := range []bool{false, true} {
		for _, protected := range []bool{false, true} {
			t.Run(
				fmt.Sprintf("secure=%t protected=%t", secure, protected),
				func(t *testing.T) {
					stream := stream_tester.New(
						t,
						stream_tester.WithSecure(secure),
						stream_tester.WithProtected(protected),
					)
					r := stream.Open()
					assert.True(t, secure == (r.ProtoMajor == 2))
					time.Sleep(5 * constant.FixtureStreamLimit)
					stream.Notifier.NotifyImmediate(
						stream_event.New("alfa", "bravo"),
					)
					assert.String(t, "data: bravo", stream.Line(r, "data: "))
					assert.Count(t, 0, stream.Reporter.Events())
				},
			)
		}
	}
}

func TestQuietStreamOutlivesLimitBehindTraffic(t *testing.T) {
	m := metric.New()
	stream := stream_tester.New(
		t,
		stream_tester.WithSecure(true),
		stream_tester.WithProtected(true),
		stream_tester.WithMiddleware(m.Traffic),
	)
	r := stream.Open()
	time.Sleep(5 * constant.FixtureStreamLimit)
	stream.Notifier.NotifyImmediate(stream_event.New("alfa", "bravo"))
	assert.String(t, "data: bravo", stream.Line(r, "data: "))
	assert.Float(
		t,
		float64(1),
		metric_tester.New(t).Sample(
			m.Registry(),
			"served_streams_open",
			map[string]string{"route": "GET /stream"},
		),
	)
}

func TestSlowRenderDeliversPush(t *testing.T) {
	for _, secure := range []bool{false, true} {
		t.Run(
			fmt.Sprintf("secure=%t", secure),
			func(t *testing.T) {
				stream := stream_tester.New(
					t,
					stream_tester.WithSecure(secure),
					stream_tester.WithRender(
						func(
							w http.ResponseWriter,
							f http.Flusher,
							_ *stream_event.Event,
						) {
							time.Sleep(5 * constant.FixtureStreamLimit)
							_, e := fmt.Fprint(w, "data: late\n\n")
							assert.NoError(t, e)
							f.Flush()
						},
					),
				)
				assert.String(
					t,
					"data: late",
					stream.Line(stream.Open(), "data: "),
				)
			},
		)
	}
}

func TestStalledReaderEndsStream(t *testing.T) {
	for _, secure := range []bool{false, true} {
		t.Run(
			fmt.Sprintf("secure=%t", secure),
			func(t *testing.T) {
				payload := strings.Repeat("x", constant.FixtureStreamFlood)
				stream := stream_tester.New(
					t,
					stream_tester.WithSecure(secure),
					stream_tester.WithRender(
						func(
							w http.ResponseWriter,
							f http.Flusher,
							_ *stream_event.Event,
						) {
							_, e := fmt.Fprint(w, payload)
							assert.Error(t, e)
							f.Flush()
						},
					),
				)
				stream.Open()
				assert.Signalled(t, stream.Ended)
			},
		)
	}
}
