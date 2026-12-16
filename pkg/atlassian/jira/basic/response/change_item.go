package response

type ChangeItem struct {
	Field           string `json:"field"`
	FieldType       string `json:"fieldtype"`
	FieldIdentifier string `json:"fieldId"`
	Old             string `json:"from"`
	OldText         string `json:"fromString"`
	New             string `json:"to"`
	NewText         string `json:"toString"`
}
