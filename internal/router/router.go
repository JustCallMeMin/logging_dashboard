package router

import (
	"net/http"
	"logging_dashboard/internal/handler"
	"github.com/rs/cors"
)

func NewRouter(logHandler *handler.LogHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/logs", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			logHandler.SubmitLog(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/logs/stream", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			logHandler.StreamLogs(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/logs/stats", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			logHandler.GetStats(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	return c.Handler(mux)
}

