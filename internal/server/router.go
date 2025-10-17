package server

import (
	"net/http"

	"github.com/afengliz/go-demo/internal/handlers"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handlers.Health)
	return mux
}
