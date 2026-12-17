package example

import (
	"context"
	"github.com/amikos-tech/chroma-go/pkg/api/v2"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/chroma"
	"github.com/funtimecoding/soil/pkg/generative/constant"
)

func Client(x context.Context) {
	c := chroma.NewEnvironment()
	defer c.Close()
	l := c.Collection(
		x,
		"col1",
		v2.WithCollectionMetadataCreate(
			v2.NewMetadata(
				v2.NewStringAttribute(constant.ChromaStringType, "hello"),
				v2.NewIntAttribute(constant.ChromaIntegerType, 1),
				v2.NewFloatAttribute(constant.ChromaFloatType, 1.1),
			),
		),
	)
	defer errors.PanicClose(l)
	c.Add(
		x,
		l,
		v2.WithIDs("1", "2"),
		v2.WithTexts("hello world", "goodbye world"),
		v2.WithMetadatas(
			v2.NewDocumentMetadata(
				v2.NewIntAttribute(constant.ChromaIntegerType, 1),
			),
			v2.NewDocumentMetadata(
				v2.NewStringAttribute(constant.ChromaStringType, "hello"),
			),
		),
	)
	console.Format("Count: %d\n", c.Count(x, l))

	for _, g := range c.QueryText(x, l, "say hello").GetDocumentsGroups() {
		for _, d := range g {
			console.Format("Document: %+v\n", d)
		}
	}

	c.DeleteIdentifiers(x, l, "1", "2")
}
