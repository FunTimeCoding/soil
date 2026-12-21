package model_session

import (
	"fmt"
	"github.com/amikos-tech/pure-onnx/ort"
	"github.com/funtimecoding/soil/pkg/errors"
)

func New(
	modelPath string,
	sequenceLength int,
) (*Session, error) {
	inputIDs := make([]int64, sequenceLength)
	attentionMask := make([]int64, sequenceLength)
	inputShape := ort.Shape{1, int64(sequenceLength)}
	inputIDsTensor, e := ort.NewTensor[int64](inputShape, inputIDs)

	if e != nil {
		return nil, fmt.Errorf("create input_ids tensor: %w", e)
	}

	attentionMaskTensor, f := ort.NewTensor[int64](inputShape, attentionMask)

	if f != nil {
		errors.Panic(inputIDsTensor.Destroy())

		return nil, fmt.Errorf("create attention_mask tensor: %w", f)
	}

	outputTensor, g := ort.NewEmptyTensor[float32](ort.Shape{1, 1})

	if g != nil {
		errors.Panic(attentionMaskTensor.Destroy())
		errors.Panic(inputIDsTensor.Destroy())

		return nil, fmt.Errorf("create output tensor: %w", g)
	}

	session, h := ort.NewAdvancedSession(
		modelPath,
		[]string{"input_ids", "attention_mask"},
		[]string{"logits"},
		[]ort.Value{inputIDsTensor, attentionMaskTensor},
		[]ort.Value{outputTensor},
		nil,
	)

	if h != nil {
		errors.Panic(outputTensor.Destroy())
		errors.Panic(attentionMaskTensor.Destroy())
		errors.Panic(inputIDsTensor.Destroy())

		return nil, fmt.Errorf("create rerank session: %w", h)
	}

	return &Session{
		InputIDs:            inputIDs,
		AttentionMask:       attentionMask,
		InputIDsTensor:      inputIDsTensor,
		AttentionMaskTensor: attentionMaskTensor,
		OutputTensor:        outputTensor,
		Session:             session,
	}, nil
}
