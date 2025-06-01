package controller

import (
	"encoding/json"
	"errors"
	"homework_4/internal/datasource"
	"homework_4/model"
	"homework_4/pkg"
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
	var req model.SetRequest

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
		if errors.Is(err, pkg.ErrNotFound) {
			http.Error(w, "Key not found", http.StatusNotFound)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}

		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Println("failed to write response:", err)
	}
}
