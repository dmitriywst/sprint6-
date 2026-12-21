package main

import (
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	srv := server.New()
	log.Fatal(srv.ListenAndServe())
}
