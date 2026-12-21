package server

import (
	"net/http"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

func New() *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.Index)
	mux.HandleFunc("/upload", handlers.Upload)

	return &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
}
