package model

type SetRequest struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}
