package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/domain/content_hash"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
	"maps"
)

func (c *Client) PostDocument(
	x context.Context,
	b client.PostDocumentJSONRequestBody,
) (*client.PushOutcome, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.PushFailure[b.Path]; e != nil {
		return nil, e
	}

	c.Pushed = append(c.Pushed, b)
	body := b.Body
	metadata := map[string][]string{}

	if b.Metadata != nil {
		maps.Copy(metadata, *b.Metadata)
	}

	if b.SourceType != nil && *b.SourceType != "" {
		metadata[constant.SourceType] = []string{*b.SourceType}
	}

	c.documents[key(b.Collection, b.Path)] = &client.SearchResult{
		Collection:  b.Collection,
		Path:        b.Path,
		Body:        &body,
		Hash:        content_hash.Sum(b.Body),
		Metadata:    &metadata,
		FilePath:    key(b.Collection, b.Path),
		VirtualPath: key(b.Collection, b.Path),
	}

	return &client.PushOutcome{}, nil
}
