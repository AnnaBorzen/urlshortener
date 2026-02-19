package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	router *chi.Mux
	server *http.Server
}

func NewServer() *Server {
	r := chi.NewRouter()

	r.Use(Logger)

	r.Get("/{short_url}", GetOriginalURL)
	r.Post("/shorten", ShorteningURL)

	return &Server{
		router: r,
	}
}

func (s *Server) Start() error {
	if err := http.ListenAndServe(":8085", s.router); err != nil {
		return err
	}
	return nil
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)

		log.Printf(
			"%s\t%s\t%s\t%s",
			r.Method,
			r.RequestURI,
			time.Since(start),
			r.UserAgent(),
		)
	})
}
