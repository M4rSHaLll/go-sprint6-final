package server

import (
	"log"
	"net/http"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	HttpServer *http.Server
	Log        *log.Logger
}

func NewServer(log *log.Logger) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.RootHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	return &Server{
		HttpServer: &http.Server{
			Addr:    ":8080",
			Handler: mux,
		},
		Log: log,
	}
}
