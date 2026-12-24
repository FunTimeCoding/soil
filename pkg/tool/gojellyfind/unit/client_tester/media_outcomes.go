package client_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/face"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/client"
)

func MediaOutcomes(
	x context.Context,
	f face.Client,
) []string {
	var result []string
	record := func(
		v any,
		e error,
	) {
		result = append(result, outcomeText(v, e))
	}
	record(f.GetItem(x, ""))
	record(f.GetItem(x, "missing"))
	record(f.GetItem(x, "movie-1"))
	record(f.GetEpisodes(x, ""))
	record(f.GetEpisodes(x, "series-1"))
	record(f.GetTracks(x, ""))
	record(f.GetTracks(x, "album-1"))
	record(f.ListLibraries(x))
	record(f.ListSessions(x))
	record(f.SearchItems(x, &client.SearchItemsParams{Q: "alfa"}))
	record(
		f.SearchItems(
			x,
			&client.SearchItemsParams{Types: new("Episode, Audio")},
		),
	)
	record(
		f.SearchItems(
			x,
			&client.SearchItemsParams{Page: new(2), PageSize: new(1)},
		),
	)
	record(
		nil,
		f.Play(x, "", client.PlayJSONRequestBody{ItemIds: []string{"a"}}),
	)
	record(nil, f.Play(x, "session-1", client.PlayJSONRequestBody{}))
	record(
		nil,
		f.Play(
			x,
			"session-1",
			client.PlayJSONRequestBody{ItemIds: []string{"movie-1"}},
		),
	)
	record(
		nil,
		f.PlaybackCommand(
			x,
			"session-1",
			client.PlaybackCommandJSONRequestBody{},
		),
	)
	record(
		nil,
		f.PlaybackCommand(
			x,
			"session-1",
			client.PlaybackCommandJSONRequestBody{Command: "Pause"},
		),
	)
	record(
		nil,
		f.SetVolume(
			x,
			"session-1",
			client.SetVolumeJSONRequestBody{Level: 101},
		),
	)
	record(
		nil,
		f.SetVolume(x, "session-1", client.SetVolumeJSONRequestBody{Level: 40}),
	)

	return result
}
