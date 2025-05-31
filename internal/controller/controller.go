package controller

import (
	"encoding/json"
	"homework_4/internal/datasource"
	"log"
	"net/http"
)

type Client struct {
	source datasource.Datasource
}

func New(source datasource.Datasource) *Client {
	return &Client{
		source: source,
	}
}

func (c *Client) SetHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key   string `json:"key"`
		Value any    `json:"value"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := c.source.Set(r.Context(), req.Key, req.Value)
	if err != nil {
		http.Error(w, "failed to set cache", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (c *Client) GetHandler(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "key is required", http.StatusBadRequest)
		return
	}

	value, err := c.source.Get(r.Context(), key)
	if err != nil {
		http.Error(w, "key not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Println("failed to write response:", err)
	}
}
